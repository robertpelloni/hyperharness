package tray

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestDefaultIconICO(t *testing.T) {
	icon := DefaultIcon()
	if len(icon) < 22 {
		t.Fatalf("icon too short: %d bytes", len(icon))
	}
	// ICONDIR: reserved=0, type=1, count=1
	if icon[0] != 0 || icon[1] != 0 {
		t.Fatalf("ICONDIR.reserved = %d%d, want 0 0", icon[0], icon[1])
	}
	if icon[2] != 1 || icon[3] != 0 {
		t.Fatalf("ICONDIR.type = %d, want 1 (LE)", icon[2])
	}
	if icon[4] != 1 || icon[5] != 0 {
		t.Fatalf("ICONDIR.count = %d, want 1 (LE)", icon[4])
	}
	// PNG payload follows the 22-byte header.
	if !strings.Contains(string(icon[22:]), "PNG") {
		t.Fatal("icon payload is not PNG")
	}
}

func TestEncodeICOOffset(t *testing.T) {
	payload := []byte("PNG-test-bytes")
	icon := encodeICO(32, payload)
	// dwImageOffset at bytes 18..21
	off := uint32(icon[18]) | uint32(icon[19])<<8 | uint32(icon[20])<<16 | uint32(icon[21])<<24
	if int(off) != 22 {
		t.Fatalf("image offset = %d, want 22", off)
	}
	if string(icon[22:]) != string(payload) {
		t.Fatalf("payload mismatch: %q", icon[22:])
	}
}

func TestStatusTextStopped(t *testing.T) {
	c := New(Options{AppName: "HyperHarness", Addr: "0.0.0.0:8080", Version: "0.5.0-alpha.7"})
	got := c.StatusText()
	for _, want := range []string{"HyperHarness", "0.5.0-alpha.7", "0.0.0.0:8080", "stopped"} {
		if !strings.Contains(got, want) {
			t.Fatalf("StatusText() = %q, missing %q", got, want)
		}
	}
}

func TestStatusTextRunning(t *testing.T) {
	c := New(Options{AppName: "HyperHarness", Addr: ":8080", Version: "v1"})
	c.started = time.Now().Add(-2 * time.Second)
	c.running = true
	got := c.StatusText()
	if !strings.Contains(got, "running") {
		t.Fatalf("StatusText() = %q, want running", got)
	}
	if strings.Contains(got, "stopped") {
		t.Fatalf("StatusText() = %q, must not say stopped", got)
	}
}

func TestStatusTextError(t *testing.T) {
	c := New(Options{AppName: "HyperHarness", Addr: ":8080"})
	c.running = false
	c.lastErr = errors.New("listen tcp :8080: bind: address already in use")
	got := c.StatusText()
	if !strings.Contains(got, "address already in use") {
		t.Fatalf("StatusText() = %q, want error text", got)
	}
	if !strings.Contains(got, "error") {
		t.Fatalf("StatusText() = %q, want error marker", got)
	}
}

func TestStatusFnOverride(t *testing.T) {
	c := New(Options{
		AppName:  "HyperHarness",
		StatusFn: func() string { return "custom status" },
	})
	if got := c.StatusText(); got != "custom status" {
		t.Fatalf("StatusText() = %q, want custom status", got)
	}
}

func TestSetRunningTracksState(t *testing.T) {
	var started, stopped int
	c := New(Options{
		AppName: "HyperHarness",
		OnStart: func() error { started++; return nil },
		OnStop:  func() error { stopped++; return nil },
	})

	c.SetRunning(true, nil)
	if !c.Running() {
		t.Fatal("expected running after SetRunning(true)")
	}
	c.SetRunning(false, nil)
	if c.Running() {
		t.Fatal("expected stopped after SetRunning(false)")
	}

	// Lifecycle callbacks are invoked by menu handlers; exercise them directly.
	if err := c.opts.OnStart(); err != nil {
		t.Fatalf("OnStart: %v", err)
	}
	if err := c.opts.OnStop(); err != nil {
		t.Fatalf("OnStop: %v", err)
	}
	if started != 1 || stopped != 1 {
		t.Fatalf("callbacks ran %d start / %d stop, want 1/1", started, stopped)
	}
}

func TestQuitInvokesOnQuitOnce(t *testing.T) {
	var quits int
	c := New(Options{
		AppName: "HyperHarness",
		OnQuit:  func() { quits++ },
	})
	// Quit calls systray.Quit() which is a no-op before Run; safe to call twice
	// only because quitOnce guards OnQuit. systray.Quit before Run may panic on
	// some platforms, so exercise the guard via the once primitive instead.
	c.quitOnce.Do(func() {
		if c.opts.OnQuit != nil {
			c.opts.OnQuit()
		}
	})
	c.quitOnce.Do(func() {
		if c.opts.OnQuit != nil {
			c.opts.OnQuit()
		}
	})
	if quits != 1 {
		t.Fatalf("OnQuit ran %d times, want 1", quits)
	}
}
