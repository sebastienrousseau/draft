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
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/internal/extractcache"
)

// The olmocr reader sends each page, as an image, to olmOCR, a vision model
// trained to read documents (allenai/olmocr), and takes back Markdown with
// tables and LaTeX maths. It talks to the model the way the olmocr toolkit
// does, through an OpenAI-style chat completions endpoint, which both Ollama
// (/v1) and a vLLM server provide: one client covers a model on this machine
// and one on a GPU elsewhere. See ADR 0020.

// OCRServer is where the olmocr reader sends pages. A zero field takes its
// default: a local Ollama and the quantised olmOCR-2 model.
type OCRServer struct {
	URL   string // chat completions base, e.g. http://127.0.0.1:11434/v1
	Model string
	// Cache keeps each page the model read; nil reads every page afresh.
	Cache *extractcache.Cache
	// ReportReader names readers that supplied successful, nonempty text.
	// The model is the requested OCR model, including for cached readings.
	ReportReader func(reader, model string)
}

const (
	// DefaultOCRURL is Ollama's OpenAI-style endpoint on this machine.
	DefaultOCRURL = "http://127.0.0.1:11434/v1"
	// DefaultOCRModel is olmOCR-2 quantised to 4 bits, about 5 GB, which
	// Ollama runs on a machine without a GPU, slowly.
	DefaultOCRModel = "hf.co/lmstudio-community/olmOCR-2-7B-1025-GGUF:Q4_K_M"

	// olmocrPrompt is the toolkit's build_no_anchoring_v4_yaml_prompt,
	// verbatim (its "LateX" included): the model was trained on it.
	olmocrPrompt = "Attached is one page of a document that you must process. " +
		"Just return the plain text representation of this document as if you were reading it naturally. Convert equations to LateX and tables to HTML.\n" +
		"If there are any figures or charts, label them with the following markdown syntax ![Alt text describing the contents of the figure](page_startx_starty_width_height.png)\n" +
		"Return your output as markdown, with a front matter section on top specifying values for the primary_language, is_rotation_valid, rotation_correction, is_table, and is_diagram parameters."

	// olmocrImageDim is the toolkit's default longest side for a page image.
	olmocrImageDim = 1288
	// olmocrMaxTokens is the toolkit's limit on one page's answer.
	olmocrMaxTokens = 8000
	// olmocrMaxResponse caps what is read back for one page.
	olmocrMaxResponse = 4 << 20
)

// olmocrTemperatures are the attempts at one page: the toolkit starts at 0.1
// and raises the temperature when an answer is cut off or malformed.
var olmocrTemperatures = []float64{0.1, 0.3}

// ErrOCRServer marks a failure of the server rather than of one page: it is
// not retried, and it stops the run, because every page would fail the same
// way.
var ErrOCRServer = errors.New("olmocr server")

func (s OCRServer) withDefaults() OCRServer {
	if s.URL == "" {
		s.URL = DefaultOCRURL
	}
	if s.Model == "" {
		s.Model = DefaultOCRModel
	}
	s.URL = strings.TrimRight(s.URL, "/")
	return s
}

// extractOlmOCR reads every page of a PDF with olmOCR.
func extractOlmOCR(ctx context.Context, path string, srv OCRServer) (string, error) {
	pages, err := pdftotextPages(ctx, path)
	if err != nil {
		return "", err
	}
	all := make([]int, len(pages))
	for i := range all {
		all[i] = i
	}
	return readPagesWithOCR(ctx, path, srv, pages, all)
}

// pdftotextPages is pdftotext's text of each page: it writes a form feed
// after every page, the last included.
func pdftotextPages(ctx context.Context, path string) ([]string, error) {
	out, err := runTool(ctx, 120*time.Second, "pdftotext", path, "-")
	if err != nil {
		return nil, fmt.Errorf("pdftotext: %w", err)
	}
	return strings.Split(strings.TrimSuffix(out, "\f"), "\f"), nil
}

// readPagesWithOCR replaces the pages listed in pick, counted from 0, with
// olmOCR's reading of them. A page the model cannot read keeps pdftotext's
// text, as the toolkit falls back to it; a server that cannot be reached
// fails the run.
func readPagesWithOCR(ctx context.Context, path string, srv OCRServer, pages []string, pick []int) (string, error) {
	dir, err := os.MkdirTemp("", "draft-olmocr-")
	if err != nil {
		return "", fmt.Errorf("olmocr: could not create a work directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	run := ocrRun{c: ocrClient{srv: srv.withDefaults(), http: &http.Client{}}}
	out := append([]string(nil), pages...)
	vision := make([]bool, len(pages))
	for _, i := range pick {
		img, err := renderPage(ctx, path, i+1, dir)
		if err != nil {
			return "", err
		}
		text, ok, err := run.page(ctx, img)
		if err != nil {
			return "", err
		}
		if ok {
			out[i] = text
			vision[i] = true
		}
	}
	text := NormaliseSpace(strings.Join(out, "\f"))
	if text == "" {
		return "", ErrNoTextLayer
	}
	reportOCRPages(srv, out, vision)
	return text, nil
}

// ocrRun is one document's pass over its pages. How long the model took on
// the pages it answered decides how long the next may take, and whether a
// timeout stops the run.
type ocrRun struct {
	c    ocrClient
	took []time.Duration
}

// page reads one page and reports whether the text is the model's; when it
// is not, the page keeps pdftotext's. An error stops the run.
func (r *ocrRun) page(ctx context.Context, png []byte) (string, bool, error) {
	start := time.Now()
	text, cached, err := r.c.readCached(ctx, png, pageLimit(r.took))
	if stop := r.c.stopFor(err, len(r.took)); stop != nil {
		return "", false, stop
	}
	if err != nil {
		return "", false, nil
	}
	// A page from the cache says nothing about whether the server answers,
	// or how fast, so only the model's own readings are counted.
	if !cached {
		r.took = append(r.took, time.Since(start))
	}
	return text, true, nil
}

// renderPage renders one page, counted from 1, to a PNG whose longer side is
// olmocrImageDim pixels.
func renderPage(ctx context.Context, path string, page int, dir string) ([]byte, error) {
	prefix := filepath.Join(dir, "page")
	n := strconv.Itoa(page)
	if _, err := runTool(ctx, 120*time.Second, "pdftoppm", "-png", "-singlefile", "-f", n, "-l", n,
		"-scale-to", strconv.Itoa(olmocrImageDim), path, prefix); err != nil {
		return nil, fmt.Errorf("pdftoppm: %w", err)
	}
	img, err := readCappedLimit(prefix+".png", MaxSourceBytes)
	if err != nil {
		return nil, fmt.Errorf("pdftoppm: %w", err)
	}
	return img, nil
}

type ocrClient struct {
	srv  OCRServer
	http *http.Client
}

// olmocrPageTimeout bounds one page. A 7B model on a laptop takes minutes,
// not seconds. A variable so that tests need not wait it out.
var olmocrPageTimeout = 10 * time.Minute

// olmocrPageFloor and olmocrSlowFactor set the limit once the model has
// answered: a page may take olmocrSlowFactor times the answered pages'
// median, but never less than the floor. On olmOCR-Bench the slowest page
// the model finished took about three times the median, and the pages it
// never finished each held the run to the full limit, so four times the
// median gives up on those sooner without cutting off a page it would read.
var olmocrPageFloor = time.Minute

const olmocrSlowFactor = 4

// pageLimit is how long the next page may take, given how long the pages
// the model answered took. Before any answer nothing says what is normal for
// this machine and model, so the fixed limit applies. With an even count the
// upper of the two middle values is taken, which errs towards waiting.
func pageLimit(took []time.Duration) time.Duration {
	if len(took) == 0 {
		return olmocrPageTimeout
	}
	median := slices.Sorted(slices.Values(took))[len(took)/2]
	return min(olmocrPageTimeout, max(olmocrPageFloor, olmocrSlowFactor*median))
}

// ErrPageTimeout is a page that outlasted olmocrPageTimeout. Once the model
// has read a page, it is that page's fault, and the page keeps pdftotext's
// text; before, the run stops with ErrOCRServer too, since nothing shows the
// server works.
var ErrPageTimeout = errors.New("olmocr: the page took longer than the limit")

// Ollama aborts an answer that repeats itself with a 500, which says nothing
// about the server: the same page read again at a higher temperature usually
// succeeds, so it is retried as a cut-off answer is.
var (
	ollamaRepeatAbort = []byte("token repeat limit reached")
	errModelLooped    = errors.New("olmocr: the model repeated itself on the page")
)

// readCached is readPage through the cache, and reports whether the text
// came from it. Only a page the model read is stored: pdftotext's text is
// never kept under olmOCR's name, and a page that fell back is asked again
// next time.
func (c ocrClient) readCached(ctx context.Context, png []byte, limit time.Duration) (string, bool, error) {
	key := c.pageKey(png)
	if text, ok := c.srv.Cache.Get(key); ok && text != "" {
		return text, true, nil
	}
	text, err := c.readPage(ctx, png, limit)
	if err == nil {
		// A failed write costs a second reading of this page next run,
		// nothing in this one.
		_ = c.srv.Cache.Put(key, text)
	}
	return text, false, err
}

// pageKey addresses one page's reading by everything that shapes it: the
// image itself, the prompt and the model. The server's address is left out,
// since the same model reads the same page alike on this machine or another.
func (c ocrClient) pageKey(png []byte) string {
	return extractcache.Key(string(png), "olmocr-page", olmocrPrompt, "", c.srv.Model)
}

// readPage asks for one page, raising the temperature after an answer that
// is cut off or carries no front matter. limit bounds the page, not each
// attempt: a page that is cut off and then asked again is still one page.
func (c ocrClient) readPage(ctx context.Context, png []byte, limit time.Duration) (string, error) {
	deadline := time.Now().Add(limit)
	var err error
	for _, temp := range olmocrTemperatures {
		var text string
		text, err = c.attempt(ctx, png, temp, deadline)
		// Empty text, including discarded figure labels, is not a reading.
		if err == nil && text == "" {
			err = ErrNoTextLayer
		}
		if err == nil || errors.Is(err, ErrOCRServer) || errors.Is(err, errRotated) || errors.Is(err, ErrPageTimeout) {
			return text, err
		}
	}
	return "", err
}

// stopFor is the error that stops a run, if err is one: a server failure,
// or a page that outlasted the limit before the model had read any page.
func (c ocrClient) stopFor(err error, read int) error {
	if errors.Is(err, ErrPageTimeout) && read == 0 {
		err = fmt.Errorf("%w at %s: no answer within %v on the first page: %w", ErrOCRServer, c.srv.URL, olmocrPageTimeout, err)
	}
	if errors.Is(err, ErrOCRServer) {
		return fmt.Errorf("%w; is it running, and has it the model? (ollama pull %s), or use --reader pdftotext", err, c.srv.Model)
	}
	return nil
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

func (c ocrClient) attempt(ctx context.Context, png []byte, temp float64, deadline time.Time) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model": c.srv.Model,
		"messages": []any{map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "text", "text": olmocrPrompt},
			map[string]any{"type": "image_url", "image_url": map[string]string{
				"url": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)}},
		}}},
		"max_tokens":  olmocrMaxTokens,
		"temperature": temp,
	})
	if err != nil {
		return "", err
	}
	raw, err := c.post(ctx, body, deadline)
	if err != nil {
		return "", err
	}
	var r chatResponse
	if err := json.Unmarshal(raw, &r); err != nil || len(r.Choices) == 0 {
		return "", fmt.Errorf("%w: an answer that is not a chat completion", ErrOCRServer)
	}
	if r.Choices[0].FinishReason != "stop" {
		return "", fmt.Errorf("the answer was cut off (%s)", r.Choices[0].FinishReason)
	}
	return pageText(r.Choices[0].Message.Content)
}

func (c ocrClient) post(parent context.Context, body []byte, deadline time.Time) ([]byte, error) {
	ctx, cancel := context.WithDeadline(parent, deadline)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.srv.URL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, c.requestError(parent, err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, c.requestError(parent, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, olmocrMaxResponse))
	if err != nil {
		return nil, c.requestError(parent, err)
	}
	if resp.StatusCode != http.StatusOK && bytes.Contains(raw, ollamaRepeatAbort) {
		return nil, errModelLooped
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w at %s: %s: %s", ErrOCRServer, c.srv.URL, resp.Status, firstLine(string(raw)))
	}
	return raw, nil
}

// requestError keeps a page deadline independent of how far the HTTP
// response progressed. Parent cancellation still stops the complete run.
func (c ocrClient) requestError(parent context.Context, err error) error {
	if errors.Is(err, context.DeadlineExceeded) && parent.Err() == nil {
		return ErrPageTimeout
	}
	return fmt.Errorf("%w at %s: %w", ErrOCRServer, c.srv.URL, err)
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

// OCRModelServed reports whether the server lists the model, so --doctor
// can say before a run what the run would otherwise find on its first page.
func OCRModelServed(ctx context.Context, srv OCRServer) error {
	srv = srv.withDefaults()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/models", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("no server at %s", srv.URL)
	}
	defer func() { _ = resp.Body.Close() }()
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, olmocrMaxResponse)).Decode(&list); err != nil {
		return fmt.Errorf("%s does not list its models", srv.URL)
	}
	for _, m := range list.Data {
		if m.ID == srv.Model {
			return nil
		}
	}
	return fmt.Errorf("%s does not serve %s (ollama pull %s)", srv.URL, srv.Model, srv.Model)
}
