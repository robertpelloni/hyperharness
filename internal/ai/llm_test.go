package ai

// Tests for the streaming callback paths that were previously untested
// (TODO Phase 7 gap): SSE/NDJSON parsing, streaming-callback error
// propagation, and token accounting. These drive the real StreamChat
// implementations against httptest.Server, so no live API is contacted.
//
// Covered here:
//   - OpenAIProvider.StreamChat: SSE `data: ` framing, `[DONE]` terminator,
//     per-chunk callback delivery, callback error propagation, token
//     accounting via usage.completion_tokens, non-200 handling.
//   - OllamaProvider.StreamChat: NDJSON framing, `done` termination,
//     malformed-line tolerance, callback error propagation.
//
// Deliberately exercises error/edge states (callback returns error, server
// 500, malformed stream lines) rather than only the happy path.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// sseServer returns a test server that writes raw SSE lines then closes.
func sseServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Assert the request is framed as a streaming chat call.
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func TestOpenAIStreamChatParsesSSEAndAccumulates(t *testing.T) {
	stream := strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"Hello"}}]}`,
		``,
		`data: {"choices":[{"delta":{"content":" world"}}]}`,
		``,
		`data: {"choices":[{"delta":{"content":"!"}}],"usage":{"completion_tokens":3}}`,
		``,
		`data: [DONE]`,
		``,
	}, "\n")

	srv := sseServer(t, http.StatusOK, stream)
	defer srv.Close()

	p := &OpenAIProvider{APIKey: "test-key", BaseURL: srv.URL}

	var got []string
	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}},
		func(chunk string) error {
			got = append(got, chunk)
			return nil
		})
	if err != nil {
		t.Fatalf("StreamChat returned error: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}

	// Content accumulation: chunks concatenated in order.
	if resp.Content != "Hello world!" {
		t.Errorf("Content = %q, want %q", resp.Content, "Hello world!")
	}
	// Callback delivered each content delta, in order.
	want := []string{"Hello", " world", "!"}
	if len(got) != len(want) {
		t.Fatalf("callback called %d times, want %d (got %v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("callback chunk[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	// Token accounting: usage.completion_tokens captured.
	if resp.Usage.OutputTokens != 3 {
		t.Errorf("Usage.OutputTokens = %d, want 3", resp.Usage.OutputTokens)
	}
	if resp.Provider != "openai" {
		t.Errorf("Provider = %q, want %q", resp.Provider, "openai")
	}
	if resp.Model != "test-model" {
		t.Errorf("Model = %q, want %q", resp.Model, "test-model")
	}
}

func TestOpenAIStreamChatCallbackErrorPropagates(t *testing.T) {
	stream := strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"first"}}]}`,
		``,
		`data: {"choices":[{"delta":{"content":"second"}}]}`,
		``,
		`data: [DONE]`,
		``,
	}, "\n")

	srv := sseServer(t, http.StatusOK, stream)
	defer srv.Close()

	p := &OpenAIProvider{APIKey: "test-key", BaseURL: srv.URL}

	sentinel := errors.New("consumer aborted")
	var calls int
	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}},
		func(chunk string) error {
			calls++
			return sentinel
		})

	// Callback error must surface and short-circuit the stream.
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v, want sentinel %v", err, sentinel)
	}
	if resp != nil {
		t.Errorf("expected nil response on callback error, got %+v", resp)
	}
	// Must stop at the first failing chunk (not deliver "second").
	if calls != 1 {
		t.Errorf("callback invoked %d times, want 1 (should abort on first error)", calls)
	}
}

func TestOpenAIStreamChatNon200ReturnsError(t *testing.T) {
	srv := sseServer(t, http.StatusInternalServerError, `{"error":{"message":"boom"}}`)
	defer srv.Close()

	p := &OpenAIProvider{APIKey: "test-key", BaseURL: srv.URL}

	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}}, nil)
	if err == nil {
		t.Fatal("expected error on HTTP 500, got nil")
	}
	if resp != nil {
		t.Errorf("expected nil response on error, got %+v", resp)
	}
	if !strings.Contains(err.Error(), "OpenAI API error") {
		t.Errorf("error %q should mention OpenAI API error", err.Error())
	}
	// The error should carry the status and upstream body for debugging.
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error %q should include status code 500", err.Error())
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error %q should include upstream body", err.Error())
	}
}

func TestOpenAIStreamChatToleratesMalformedLines(t *testing.T) {
	// Non-`data:` lines, malformed JSON, and empty deltas must be skipped
	// without aborting the stream or invoking the callback spuriously.
	stream := strings.Join([]string{
		`: keepalive comment`,
		`data: {this is not json}`,
		`data: {"choices":[{"delta":{}}]}`, // empty content delta
		`event: message`,
		`data: {"choices":[{"delta":{"content":"ok"}}]}`,
		`data: [DONE]`,
		``,
	}, "\n")

	srv := sseServer(t, http.StatusOK, stream)
	defer srv.Close()

	p := &OpenAIProvider{APIKey: "test-key", BaseURL: srv.URL}

	var got []string
	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}},
		func(chunk string) error {
			got = append(got, chunk)
			return nil
		})
	if err != nil {
		t.Fatalf("StreamChat returned error on malformed lines: %v", err)
	}
	if resp.Content != "ok" {
		t.Errorf("Content = %q, want %q", resp.Content, "ok")
	}
	// Only the one valid content delta should reach the callback.
	if len(got) != 1 || got[0] != "ok" {
		t.Errorf("callback chunks = %v, want [ok]", got)
	}
}

func TestOpenAIStreamChatNilCallbackStillAccumulates(t *testing.T) {
	stream := strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"no-callback"}}]}`,
		`data: [DONE]`,
		``,
	}, "\n")

	srv := sseServer(t, http.StatusOK, stream)
	defer srv.Close()

	p := &OpenAIProvider{APIKey: "test-key", BaseURL: srv.URL}

	// nil callback must not panic and content must still be collected.
	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}}, nil)
	if err != nil {
		t.Fatalf("StreamChat with nil callback errored: %v", err)
	}
	if resp.Content != "no-callback" {
		t.Errorf("Content = %q, want %q", resp.Content, "no-callback")
	}
}

func TestOpenAIStreamChatTokenAccountingLastUsageWins(t *testing.T) {
	// Multiple usage reports: the parser keeps the last non-zero
	// completion_tokens, matching the reference implementation.
	stream := strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"a"}}],"usage":{"completion_tokens":1}}`,
		`data: {"choices":[{"delta":{"content":"b"}}],"usage":{"completion_tokens":0}}`,
		`data: {"choices":[{"delta":{"content":"c"}}],"usage":{"completion_tokens":42}}`,
		`data: [DONE]`,
		``,
	}, "\n")

	srv := sseServer(t, http.StatusOK, stream)
	defer srv.Close()

	p := &OpenAIProvider{APIKey: "test-key", BaseURL: srv.URL}

	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}}, nil)
	if err != nil {
		t.Fatalf("StreamChat errored: %v", err)
	}
	if resp.Usage.OutputTokens != 42 {
		t.Errorf("Usage.OutputTokens = %d, want 42 (last non-zero usage)", resp.Usage.OutputTokens)
	}
}

func TestOllamaStreamChatParsesNDJSONAndStopsOnDone(t *testing.T) {
	// Ollama emits one JSON object per line; `done:true` terminates.
	body := strings.Join([]string{
		`{"message":{"content":"Hel"},"done":false}`,
		`{"message":{"content":"lo"},"done":false}`,
		`{"message":{"content":"!"},"done":true,"prompt_eval_count":7,"eval_count":3}`,
		`{"message":{"content":"AFTER_DONE"},"done":false}`, // must be ignored
		``,
	}, "\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	p := &OllamaProvider{BaseURL: srv.URL}

	var got []string
	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}},
		func(chunk string) error {
			got = append(got, chunk)
			return nil
		})
	if err != nil {
		t.Fatalf("Ollama StreamChat errored: %v", err)
	}
	if resp.Content != "Hello!" {
		t.Errorf("Content = %q, want %q", resp.Content, "Hello!")
	}
	if len(got) != 3 {
		t.Errorf("callback called %d times, want 3 (post-done line ignored), got %v", len(got), got)
	}
	if resp.Provider != "ollama" {
		t.Errorf("Provider = %q, want %q", resp.Provider, "ollama")
	}
}

func TestOllamaStreamChatCallbackErrorPropagates(t *testing.T) {
	body := strings.Join([]string{
		`{"message":{"content":"first"},"done":false}`,
		`{"message":{"content":"second"},"done":false}`,
		``,
	}, "\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	p := &OllamaProvider{BaseURL: srv.URL}

	sentinel := errors.New("stop")
	var calls int
	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}},
		func(chunk string) error {
			calls++
			return sentinel
		})
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v, want sentinel %v", err, sentinel)
	}
	if resp != nil {
		t.Errorf("expected nil response on callback error, got %+v", resp)
	}
	if calls != 1 {
		t.Errorf("callback invoked %d times, want 1", calls)
	}
}

func TestOllamaStreamChatToleratesMalformedLines(t *testing.T) {
	body := strings.Join([]string{
		`not json at all`,
		``,
		`{"message":{"content":"ok"},"done":false}`,
		`{"broken":`,
		`{"message":{"content":"end"},"done":true}`,
		``,
	}, "\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	p := &OllamaProvider{BaseURL: srv.URL}

	resp, err := p.StreamChat(context.Background(), "test-model",
		[]Message{{Role: "user", Content: "hi"}}, nil)
	if err != nil {
		t.Fatalf("Ollama StreamChat errored on malformed lines: %v", err)
	}
	if resp.Content != "okend" {
		t.Errorf("Content = %q, want %q", resp.Content, "okend")
	}
}
