// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// ocrRequest is what a test server sees of one page request.
type ocrRequest struct {
	Model       string  `json:"model"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
	Prompt      string
	PNG         []byte
	done        <-chan struct{} // closed when the client gives up
}

// fakeOCR is a chat completions server whose answer to the n-th request,
// counted from 0, is answer(n). It records every request.
type fakeOCR struct {
	mu   sync.Mutex
	reqs []ocrRequest
	srv  *httptest.Server
}

func newFakeOCR(t *testing.T, answer func(n int, req ocrRequest) (content, finish string)) *fakeOCR {
	t.Helper()
	f := &fakeOCR{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		req := decodeOCRRequest(t, r)
		req.done = r.Context().Done()
		f.mu.Lock()
		n := len(f.reqs)
		f.reqs = append(f.reqs, req)
		f.mu.Unlock()
		content, finish := answer(n, req)
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": map[string]string{"content": content}, "finish_reason": finish}}})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func decodeOCRRequest(t *testing.T, r *http.Request) ocrRequest {
	var body struct {
		ocrRequest
		Messages []struct {
			Content []struct {
				Text     string `json:"text"`
				ImageURL struct {
					URL string `json:"url"`
				} `json:"image_url"`
			} `json:"content"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Errorf("request is not JSON: %v", err)
		return ocrRequest{}
	}
	req := body.ocrRequest
	if len(body.Messages) == 1 && len(body.Messages[0].Content) == 2 {
		req.Prompt = body.Messages[0].Content[0].Text
		b64, _ := strings.CutPrefix(body.Messages[0].Content[1].ImageURL.URL, "data:image/png;base64,")
		req.PNG, _ = base64.StdEncoding.DecodeString(b64)
	}
	return req
}

func (f *fakeOCR) server() OCRServer { return OCRServer{URL: f.srv.URL + "/v1", Model: "olmocr-test"} }

func (f *fakeOCR) requests() []ocrRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]ocrRequest(nil), f.reqs...)
}

func answer(body string) string {
	return "---\nprimary_language: en\nis_rotation_valid: True\nrotation_correction: 0\nis_table: False\nis_diagram: False\n---\n" + body
}

func needPoppler(t *testing.T) {
	t.Helper()
	for _, tool := range []string{"pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
}

// Each page goes to the model once, as the toolkit sends it, and comes back
// in its place, so page numbers are counted as for pdftotext.
func TestOlmOCRReadsEachPage(t *testing.T) {
	needPoppler(t)
	f := newFakeOCR(t, func(n int, _ ocrRequest) (string, string) {
		return answer(fmt.Sprintf("Read by the model: page %d, value 0.%d.", n+1, n+1)), "stop"
	})
	text, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, f.server())
	if err != nil {
		t.Fatal(err)
	}
	reqs := f.requests()
	if len(reqs) != 4 {
		t.Fatalf("%d requests for four pages", len(reqs))
	}
	for i, r := range reqs {
		if r.Model != "olmocr-test" || r.MaxTokens != 8000 || r.Temperature != 0.1 || r.Prompt != olmocrPrompt {
			t.Errorf("request %d = model %q, max_tokens %d, temperature %v, prompt %.40q", i, r.Model, r.MaxTokens, r.Temperature, r.Prompt)
		}
		if !bytes.HasPrefix(r.PNG, []byte("\x89PNG")) {
			t.Errorf("request %d carries no PNG", i)
		}
	}
	pages := strings.Split(text, "\f")
	if len(pages) != 4 || pages[2] != "Read by the model: page 3, value 0.3." {
		t.Fatalf("pages = %q", pages)
	}
	if s := SplitDocument("p.pdf", text).Sections; len(s) == 0 || s[0].FirstPage != 1 {
		t.Errorf("sections = %+v", s)
	}
}

// A page the model cannot read keeps pdftotext's text: an answer cut off on
// both attempts, one with no front matter, one that says the page is on its
// side. Only the rotated page is not asked again.
func TestOlmOCRFallsBackToPdftotextPerPage(t *testing.T) {
	needPoppler(t)
	f := newFakeOCR(t, func(n int, _ ocrRequest) (string, string) {
		switch n {
		case 0, 1: // page 1, twice
			return answer("cut"), "length"
		case 2, 3: // page 2, twice
			return "no front matter", "stop"
		case 4: // page 3
			return strings.Replace(answer("sideways"), "is_rotation_valid: True", "is_rotation_valid: False", 1), "stop"
		}
		return answer("page four from the model"), "stop"
	})
	text, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, f.server())
	if err != nil {
		t.Fatal(err)
	}
	reqs := f.requests()
	if len(reqs) != 6 {
		t.Fatalf("%d requests, want 2 + 2 + 1 + 1", len(reqs))
	}
	if reqs[1].Temperature != 0.3 || reqs[3].Temperature != 0.3 {
		t.Errorf("a retry should raise the temperature: %v, %v", reqs[1].Temperature, reqs[3].Temperature)
	}
	pages := strings.Split(text, "\f")
	// The third page's sentence runs onto the fourth after "all three".
	for i, want := range []string{"first page", "second page", "all three", "page four from the model"} {
		if i >= len(pages) || !strings.Contains(pages[i], want) {
			t.Errorf("page %d = %q, want %q", i+1, pages, want)
		}
	}
}

// A server that cannot be reached, or that does not have the model, fails
// the run: every page would fail the same way, and pdftotext's text under
// another reader's name is not what was asked for.
func TestOlmOCRServerFailuresStopTheRun(t *testing.T) {
	needPoppler(t)
	missing := newFakeOCR(t, nil)
	down := httptest.NewServer(http.NotFoundHandler())
	downURL := down.URL
	down.Close()
	garbled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{")) }))
	defer garbled.Close()
	for name, srv := range map[string]OCRServer{
		"model not served": {URL: missing.srv.URL + "/nope", Model: "m"},
		"server down":      {URL: downURL, Model: "m"},
		"not a completion": {URL: garbled.URL, Model: "m"},
	} {
		_, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, srv)
		if err == nil || !strings.Contains(err.Error(), "ollama pull m") || !strings.Contains(err.Error(), "--reader pdftotext") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestOCRServerDefaults(t *testing.T) {
	if got := (OCRServer{}).withDefaults(); got.URL != DefaultOCRURL || got.Model != DefaultOCRModel {
		t.Errorf("zero server = %+v", got)
	}
	if got := (OCRServer{URL: "http://gpu:8000/v1/", Model: "olmocr"}).withDefaults(); got.URL != "http://gpu:8000/v1" || got.Model != "olmocr" {
		t.Errorf("given server = %+v", got)
	}
}

func TestAPageAnswerIsReadOrRefused(t *testing.T) {
	cases := []struct{ answer, want, err string }{
		{answer("Plain text."), "Plain text.", ""},
		{"\n " + answer("Leading space."), "Leading space.", ""},
		{strings.Replace(answer("Four dashes."), "\n---\n", "\n----\n", 1), "Four dashes.", ""},
		{answer("Before ![a chart of accuracy rising](page_1_2_3_4.png) after."), "Before  after.", ""},
		{answer("!![a](b)[a nested label](c)"), "", ""},
		{answer("<table><tr><td>&#33;[an encoded label](c)</td></tr></table>"), "|  |\n| --- |", ""},
		{answer("Text\n\n<table><tr><th>Model</th><th>Acc</th></tr><tr><td>Router</td><td>0.82</td></tr></table>"),
			"Text\n\n| Model | Acc |\n| --- | --- |\n| Router | 0.82 |", ""},
		// Some builds of the model (the GGUF ones Ollama serves) wrap the
		// whole answer in a Markdown code fence.
		{"```markdown\n" + answer("Fenced.") + "\n```", "Fenced.", ""},
		{"```\n" + answer("| a |\n| --- |") + "\n```\n", "| a |\n| --- |", ""},
		{answer("Keeps\n```\ncode\n```"), "Keeps\n```\ncode\n```", ""},
		{"```markdown\nprimary_language: en\nis_rotation_valid: True\n```\n\nAfter the fence.", "After the fence.", ""},
		{"primary_language: en\nis_rotation_valid: false\n---\nBare.", "", "rotated"},
		{"```\nno keys here\n```\nText", "", "no front matter"},
		{"no front matter", "", "no front matter"},
		{"---\nprimary_language: en\nunclosed", "", "not closed"},
		{strings.Replace(answer("x"), "is_rotation_valid: True", "is_rotation_valid: false", 1), "", "rotated"},
	}
	for _, c := range cases {
		got, err := pageText(c.answer)
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("pageText(%q) error = %v, want %q", c.answer, err, c.err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("pageText(%q) = %q, %v; want %q", c.answer, got, err, c.want)
		}
	}
}

// A real answer: olmOCR-2 7B (Q3_K_M, served by Ollama) on a table page of
// olmOCR-Bench, fenced as that build sends it. Rejected, the page would have
// silently kept pdftotext's flattened cells.
func TestPageTextReadsARecordedAnswer(t *testing.T) {
	b, err := os.ReadFile("testdata/olmocr-answer.md")
	if err != nil {
		t.Fatal(err)
	}
	text, err := pageText(string(b))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Table 5. Characteristics", "| Afzali et al. (2022) [75] | Rat (40) |"} {
		if !strings.Contains(text, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(text, "```") || strings.Contains(text, "is_table") {
		t.Errorf("the fence or front matter survived: %.200q", text)
	}
}

// Another real answer from the same build: the front matter alone is in a
// fence, without "---" lines, and the page follows it.
func TestPageTextReadsFencedFrontMatter(t *testing.T) {
	b, err := os.ReadFile("testdata/olmocr-answer-fenced-front.md")
	if err != nil {
		t.Fatal(err)
	}
	text, err := pageText(string(b))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(text, "single symbol \\( \\omega") || strings.Contains(text, "```") || strings.Contains(text, "is_diagram") {
		t.Errorf("text = %.200q", text)
	}
}

func TestAnHTMLTableBecomesMarkdown(t *testing.T) {
	in := `<table class="x"><thead><TR><Th colspan="2">A &amp; B</Th></TR></thead>` +
		`<tr></tr><tr><td> 1 | 2 </td><td><b>3</b>
 4</td></tr></table>`
	want := "\n\n| A & B |\n| --- |\n| 1 \\| 2 | 3 4 |\n\n"
	if got := tableMarkdown(in); got != want {
		t.Errorf("tableMarkdown = %q, want %q", got, want)
	}
}

func TestOCRModelServed(t *testing.T) {
	models := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"other"},{"id":"olmocr"}]}`))
	}))
	defer models.Close()
	down := httptest.NewServer(http.NotFoundHandler())
	downURL := down.URL
	down.Close()
	ctx := context.Background()
	if err := OCRModelServed(ctx, OCRServer{URL: models.URL + "/v1", Model: "olmocr"}); err != nil {
		t.Errorf("a listed model: %v", err)
	}
	for _, c := range []struct {
		srv  OCRServer
		want string
	}{
		{OCRServer{URL: models.URL + "/v1", Model: "absent"}, "ollama pull absent"},
		{OCRServer{URL: models.URL + "/elsewhere", Model: "olmocr"}, "does not list its models"},
		{OCRServer{URL: downURL, Model: "olmocr"}, "no server at"},
		{OCRServer{URL: "http://[::1", Model: "olmocr"}, ""},
	} {
		if err := OCRModelServed(ctx, c.srv); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v, want %q", c.srv, err, c.want)
		}
	}
}

// No figure label survives, however the answer nests them: a description
// written by the model must never reach the sections.
func FuzzPageText(f *testing.F) {
	for _, s := range []string{answer("x ![a](b) y"), answer("!![a](b)[x](y)"), answer("<table><tr><td>&#33;[a](b)</td></tr></table>"), answer("<table><tr><td>1</td></tr></table>"), "---\n---", "", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out, err := pageText(s)
		if err == nil && ocrFigure.MatchString(out) {
			t.Fatalf("a figure label survived in %q from %q", out, s)
		}
	})
}

// Answers that are not chat completions, or that hold no choice, are the
// server's fault: the run stops rather than retrying every page.
func TestOlmOCRRejectsMalformedCompletions(t *testing.T) {
	needPoppler(t)
	for name, body := range map[string]string{"not JSON": "{", "no choices": `{"choices": []}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }))
		_, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, OCRServer{URL: srv.URL, Model: "m"})
		srv.Close()
		if err == nil || !strings.Contains(err.Error(), "not a chat completion") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// slowOn answers every request but the slow ones, which outlast the page
// limit; a request that gave up stops waiting.
func slowOn(slow ...int) func(int, ocrRequest) (string, string) {
	return func(n int, req ocrRequest) (string, string) {
		for _, s := range slow {
			if n == s {
				<-req.done
			}
		}
		return answer(fmt.Sprintf("Model page, request %d.", n)), "stop"
	}
}

// A page that outlasts the limit keeps pdftotext's text, as a page the
// model cannot read does, and is not asked again: a retry would cost the
// same wait. The other pages are still read by the model.
func TestOlmOCRAPageThatTimesOutKeepsPdftotext(t *testing.T) {
	needPoppler(t)
	defer func(d time.Duration) { olmocrPageTimeout = d }(olmocrPageTimeout)
	olmocrPageTimeout = 300 * time.Millisecond
	f := newFakeOCR(t, slowOn(1))
	text, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, f.server())
	if err != nil {
		t.Fatal(err)
	}
	pages := strings.Split(text, "\f")
	if len(pages) != 4 || !strings.Contains(pages[0], "request 0") || !strings.Contains(pages[2], "request 2") ||
		strings.TrimSpace(pages[1]) != "The baseline reached an accuracy of 0.74 on the second page." {
		t.Fatalf("pages = %q", pages)
	}
	if n := len(f.requests()); n != 4 {
		t.Errorf("%d requests, want 4, one a page: a timed-out page is not retried", n)
	}
}

// A first page that outlasts the limit says nothing works yet: the run
// stops, rather than waiting the limit out on every page.
func TestOlmOCRAFirstPageThatTimesOutStopsTheRun(t *testing.T) {
	needPoppler(t)
	defer func(d time.Duration) { olmocrPageTimeout = d }(olmocrPageTimeout)
	olmocrPageTimeout = 300 * time.Millisecond
	f := newFakeOCR(t, slowOn(0))
	_, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, f.server())
	if !errors.Is(err, ErrOCRServer) || !errors.Is(err, ErrPageTimeout) || !strings.Contains(err.Error(), "first page") {
		t.Errorf("err = %v", err)
	}
	if n := len(f.requests()); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
}
