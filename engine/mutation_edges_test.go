// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/sebastienrousseau/draft/config"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProviderTransportTimeBudgets(t *testing.T) {
	original := providerDialer
	defer func() { providerDialer = original }()
	var timeouts []time.Duration
	providerDialer = func(timeout time.Duration) *net.Dialer {
		timeouts = append(timeouts, timeout)
		return original(timeout)
	}
	for _, client := range []*http.Client{newAPIClient(), newOllamaClient()} {
		transport := client.Transport.(*http.Transport)
		if transport.IdleConnTimeout != 90*time.Second {
			t.Fatalf("idle policy %s", transport.IdleConnTimeout)
		}
	}
	if len(timeouts) != 2 || timeouts[0] != 10*time.Second || timeouts[1] != 5*time.Second {
		t.Fatal(timeouts)
	}
}

func TestAPIOutputBudgetNeverSendsZeroOrExceedsDefault(t *testing.T) {
	a, _ := NewAPIEngine("api:openai", config.Config{})
	for _, n := range []int{-1, 0, 1, apiDefaultMaxTokens, apiDefaultMaxTokens + 1} {
		req, err := a.newRequest(context.Background(), Request{NumPredict: n}, "key")
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			MaxTokens int `json:"max_tokens"`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		req.Body.Close()
		want := apiDefaultMaxTokens
		if n > 0 && n < apiDefaultMaxTokens {
			want = n
		}
		if body.MaxTokens != want {
			t.Fatalf("request %d: got%d want%d", n, body.MaxTokens, want)
		}
	}
}

func TestAPIRejectsTheFirstNonSuccessStatus(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(300)
		io.WriteString(w, `{"choices":[{"message":{"content":"must not be accepted"}}]}`)
	}))
	defer server.Close()
	a := apiEngineTo(t, "api:openai", server.URL, config.Config{})
	if _, err := a.Generate(context.Background(), Request{}); err == nil {
		t.Fatal("accepted status300")
	}
}

func TestOpenAIUsageRequiresAPositiveCount(t *testing.T) {
	for _, tc := range []struct {
		in, out  int
		reported bool
	}{{0, 0, false}, {1, 0, true}, {0, 1, true}} {
		body := []byte(`{"choices":[{"message":{"content":"text"}}],"usage":{}}`)
		var data map[string]any
		json.Unmarshal(body, &data)
		data["usage"] = map[string]int{"prompt_tokens": tc.in, "completion_tokens": tc.out}
		body, _ = json.Marshal(data)
		_, _, usage, err := parseOpenAI(body)
		if err != nil || usage.Reported != tc.reported {
			t.Fatalf("%+v %v", usage, err)
		}
	}
}

func TestErrorBodiesKeepExactlyTheBoundedLength(t *testing.T) {
	exact := strings.Repeat("x", 2000)
	if truncateBody([]byte(exact)) != exact || truncateBody([]byte(exact+"x")) != exact+"…" {
		t.Fatal("error-body boundary")
	}
}

func TestACPOutputCapIncludesTheExactBoundary(t *testing.T) {
	original := providerOutputLimit
	providerOutputLimit = 4
	defer func() { providerOutputLimit = original }()
	s := &acpSession{}
	if s.add("ab") || s.add("cd") || s.text() != "abcd" || s.verdict() != nil {
		t.Fatal("exact cap rejected")
	}
	if !s.add("e") || !errors.Is(s.verdict(), ErrOutputTooLarge) || s.text() != "abcd" {
		t.Fatal("overflow not rejected")
	}
}

func TestAgyUsageWithOnlyAReportedTotal(t *testing.T) {
	var turn agyTurn
	turn.setUsage(0, 0, 1)
	if turn.usage.InputTokens != 1 || !turn.usage.Reported {
		t.Fatal(turn.usage)
	}
	var empty agyTurn
	empty.setUsage(0, 0, 0)
	if empty.usage.Reported {
		t.Fatal(empty.usage)
	}
	var output agyTurn
	output.setUsage(0, 1, 0)
	if !output.usage.Reported || output.usage.OutputTokens != 1 {
		t.Fatal(output.usage)
	}
}

func TestFirstLineAndEmptyStreamBoundaries(t *testing.T) {
	if firstLine("\nsecond") != "" {
		t.Fatal("leading newline")
	}
	var chunks []string
	if text, err := streamAll(strings.NewReader(""), func(s string) { chunks = append(chunks, s) }); err != nil || text != "" || len(chunks) != 0 {
		t.Fatalf("%q %v %+v", text, err, chunks)
	}
}

func TestOllamaUsageRequiresAPositiveCount(t *testing.T) {
	for _, tc := range []struct {
		in, out  int
		reported bool
	}{{0, 0, false}, {1, 0, true}, {0, 1, true}} {
		data, _ := json.Marshal(map[string]any{"done": true, "prompt_eval_count": tc.in, "eval_count": tc.out})
		result, err := readOllamaStream(strings.NewReader(string(data)+"\n"), nil)
		if err != nil || result.Usage.Reported != tc.reported {
			t.Fatalf("%+v %v", result, err)
		}
	}
}

func TestOllamaRejectsTheFirstNonSuccessStatus(t *testing.T) {
	o := ollamaFor(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(300)
		io.WriteString(w, `{"response":"not a successful response","done":true}`+"\n")
	})
	if _, err := o.Generate(context.Background(), Request{}); err == nil {
		t.Fatal("accepted status300")
	}
}

func TestOllamaZeroParallelismUsesOneSlot(t *testing.T) {
	t.Setenv("OLLAMA_NUM_PARALLEL", "0")
	if OllamaParallelism() != 1 {
		t.Fatal("zero slots would deadlock generation")
	}
}

func TestOnlineProbeTimeoutPolicy(t *testing.T) {
	original := dialTimeout
	defer func() { dialTimeout = original }()
	calls := 0
	dialTimeout = func(network, address string, timeout time.Duration) (net.Conn, error) {
		calls++
		if timeout != 300*time.Millisecond {
			t.Errorf("probe timeout %s", timeout)
		}
		return nil, errors.New("offline")
	}
	if IsOnline() || calls != 2 {
		t.Fatalf("online probe calls%d", calls)
	}
}

func TestOllamaHealthAndInventoryTimeoutPolicy(t *testing.T) {
	original := probeClient
	defer func() { probeClient = original }()
	var timeouts []time.Duration
	probeClient = func(d time.Duration) *http.Client { timeouts = append(timeouts, d); return original(d) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, `{"models":[]}`) }))
	defer server.Close()
	if !IsOllamaRunning(server.URL) {
		t.Fatal("health probe")
	}
	if _, err := OllamaModels(server.URL); err != nil {
		t.Fatal(err)
	}
	// An unload follows a memory-guard stop; a server that never answers
	// must not hold the stopped run open.
	if err := UnloadOllama(server.URL, "m"); err != nil {
		t.Fatal(err)
	}
	if len(timeouts) != 3 || timeouts[0] != 500*time.Millisecond || timeouts[1] != 2*time.Second || timeouts[2] != 10*time.Second {
		t.Fatal(timeouts)
	}
	originalSleep := pollSleep
	defer func() { pollSleep = originalSleep }()
	var delay time.Duration
	pollSleep = func(d time.Duration) { delay = d }
	if !waitForOllama(server.URL, time.Second) || delay != 250*time.Millisecond {
		t.Fatalf("poll delay %s", delay)
	}
}

func TestProviderParsersAcceptFramesLargerThanTheirInitialBuffer(t *testing.T) {
	text := strings.Repeat("x", 128<<10)
	cases := []struct {
		name, frame string
		parse       func(io.Reader) (string, error)
	}{
		{"claude", `{"type":"result","result":"` + text + `"}` + "\n", func(r io.Reader) (string, error) { s, _, _, e := parseStreamJSON(r, nil); return s, e }},
		{"agy", `{"event":"result","result":{"status":"SUCCESS","response":"` + text + `"}}` + "\n", func(r io.Reader) (string, error) { s, _, e := parseAgyStreamJSON(r, nil); return s, e }},
		{"ollama", `{"response":"` + text + `","done":true}` + "\n", func(r io.Reader) (string, error) { s, e := readOllamaStream(r, nil); return s.Text, e }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.parse(strings.NewReader(tc.frame))
			if err != nil || got != text {
				t.Fatalf("%d bytes %v", len(got), err)
			}
		})
	}
}

type acpReplyWriter struct{ reply func([]byte) }

func (w acpReplyWriter) Write(b []byte) (int, error) { w.reply(b); return len(b), nil }
func (w acpReplyWriter) Close() error                { return nil }

func TestACPRequestIDsIncreaseAndAnEmptyResultLeavesOutputAlone(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c := &acpConn{pending: map[int64]chan acpMessage{}}
	var ids []int64
	c.stdin = acpReplyWriter{reply: func(b []byte) {
		var m acpMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		var id int64
		if err := json.Unmarshal(m.ID, &id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		c.deliver(acpMessage{ID: m.ID})
	}}
	out := "unchanged"
	for range 2 {
		if err := c.call(ctx, "probe", nil, &out); err != nil {
			t.Fatal(err)
		}
	}
	if out != "unchanged" || len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
		t.Fatalf("output%q ids%v", out, ids)
	}
}

func TestACPExitErrorRetainsTheActualExitStatus(t *testing.T) {
	cmd := fakeExec("fail-empty")(context.Background(), "helper")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c := &acpConn{cmd: cmd, stderr: &limitedBuffer{limit: 32}}
	cause := errors.New("read failed")
	err := c.exitError(cause)
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "exit status") {
		t.Fatal(err)
	}
}

func TestACPFrameSizeIsIndependentOfTheInitialBuffer(t *testing.T) {
	text := strings.Repeat("x", 128<<10)
	frame := `{"jsonrpc":"2.0","id":1,"result":"` + text + `"}` + "\n"
	c := readACPFixture(t, frame)
	var message acpMessage
	select {
	case message = <-c.pendingResult:
	default:
		t.Fatal("reader lost its pending response")
	}
	var got string
	if err := json.Unmarshal(message.Result, &got); err != nil || got != text {
		t.Fatalf("frame %d bytes, %v", len(got), err)
	}
}

type readACPResult struct {
	pendingResult chan acpMessage
	exit          error
}

func readACPFixture(t *testing.T, frame string) readACPResult {
	t.Helper()
	cmd := fakeExec("default")(context.Background(), "helper")
	cmd.Stdout = io.Discard
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pending := make(chan acpMessage, 1)
	c := &acpConn{cmd: cmd, stderr: &limitedBuffer{limit: 32}, pending: map[int64]chan acpMessage{1: pending}, sessions: map[string]*acpSession{}, done: make(chan struct{})}
	c.read(strings.NewReader(frame))
	return readACPResult{pendingResult: pending, exit: c.exitErr}
}

func TestOllamaOutputBudgetNeverSendsZeroOrExceedsDefault(t *testing.T) {
	o := NewOllama(config.Config{PredictLength: 100})
	for _, n := range []int{-1, 0, 1, 100, 101} {
		body, err := o.requestBody(Request{NumPredict: n})
		if err != nil {
			t.Fatal(err)
		}
		var payload struct {
			Options struct {
				NumPredict int `json:"num_predict"`
			} `json:"options"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		want := 100
		if n > 0 && n < 100 {
			want = n
		}
		if payload.Options.NumPredict != want {
			t.Fatalf("request%d: got%d want%d", n, payload.Options.NumPredict, want)
		}
	}
}

func TestACPZeroTimeoutKeepsTheParentsBudget(t *testing.T) {
	withExec("acp-agent", func() {
		a, ok := NewACP("claude-acp", config.Config{})
		if !ok {
			t.Fatal("provider missing")
		}
		defer a.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := a.Generate(ctx, Request{Prompt: "zero configured timeout"}); err != nil {
			t.Fatal(err)
		}
	})
}
