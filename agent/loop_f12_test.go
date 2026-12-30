package agent

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/robertpelloni/hyperharness/internal/ai"
)

// f12FakeProvider: StreamChat either answers immediately or emits one
// chunk and then hangs until its context is cancelled (a dead stream).
type f12FakeProvider struct {
	hang bool
}

func (f *f12FakeProvider) GenerateText(ctx context.Context, model string, messages []ai.Message) (*ai.LLMResponse, error) {
	return &ai.LLMResponse{Content: "ok"}, nil
}

func (f *f12FakeProvider) StreamChat(ctx context.Context, model string, messages []ai.Message, callback func(string) error) (*ai.LLMResponse, error) {
	if f.hang {
		_ = callback("partial")
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if err := callback("done"); err != nil {
		return nil, err
	}
	return &ai.LLMResponse{Content: "done"}, nil
}

func TestCallWithDeadlineTimeout(t *testing.T) {
	start := time.Now()
	_, _, timedOut := callWithDeadline(100*time.Millisecond, func() (string, error) {
		time.Sleep(30 * time.Second)
		return "never", nil
	})
	if !timedOut {
		t.Fatal("expected timedOut=true for a 30s fn under a 100ms deadline")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("deadline did not fire promptly: %s", time.Since(start))
	}
}

func TestCallWithDeadlineCompletes(t *testing.T) {
	out, err, timedOut := callWithDeadline(5*time.Second, func() (string, error) {
		return "value", nil
	})
	if timedOut || err != nil || out != "value" {
		t.Fatalf("got out=%q err=%v timedOut=%v", out, err, timedOut)
	}
}

func TestCallWithDeadlineDisabled(t *testing.T) {
	out, _, timedOut := callWithDeadline(0, func() (string, error) {
		return "direct", nil
	})
	if timedOut || out != "direct" {
		t.Fatalf("got out=%q timedOut=%v", out, timedOut)
	}
}

func TestStreamInactivityDeadlineEndsRun(t *testing.T) {
	loop := NewAgentLoop(AgentLoopConfig{
		Provider:                &f12FakeProvider{hang: true},
		ProviderName:            "fake",
		Model:                   "fake",
		WorkingDir:              t.TempDir(),
		ToolTimeout:             time.Second,
		StreamInactivityTimeout: time.Second,
	})
	start := time.Now()
	_, err := loop.Run(context.Background(), "hi")
	if err == nil {
		t.Fatal("expected an F12 error for a stream that hangs after one chunk")
	}
	if !strings.Contains(err.Error(), "F12") {
		t.Fatalf("expected F12 error, got: %v", err)
	}
	if time.Since(start) > 15*time.Second {
		t.Fatalf("inactivity deadline did not end the run promptly: %s", time.Since(start))
	}
}

func TestStreamHealthyRunCompletes(t *testing.T) {
	loop := NewAgentLoop(AgentLoopConfig{
		Provider:                &f12FakeProvider{},
		ProviderName:            "fake",
		Model:                   "fake",
		WorkingDir:              t.TempDir(),
		ToolTimeout:             time.Second,
		StreamInactivityTimeout: 5 * time.Second,
	})
	out, err := loop.Run(context.Background(), "hi")
	if err != nil {
		t.Fatalf("healthy run errored: %v", err)
	}
	if out != "done" {
		t.Fatalf("expected final content 'done', got %q", out)
	}
}
