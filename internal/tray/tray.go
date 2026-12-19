// Package tray wires a native system-tray icon to the HyperHarness daemon so a
// desktop resident install can inspect status and stop/restart/quit cleanly.
package tray

import (
	"fmt"
	"sync"
	"time"

	"fyne.io/systray"
)

// Options configure the tray icon and the daemon lifecycle callbacks.
type Options struct {
	// AppName is the tray tooltip / menu title prefix.
	AppName string
	// Tooltip is the hover text for the tray icon.
	Tooltip string
	// Icon is the tray icon image in .ico form. Empty uses DefaultIcon().
	Icon []byte
	// Addr is the listen address shown in status (e.g. "0.0.0.0:8080").
	Addr string
	// Version is shown in the status line.
	Version string
	// OnStart (re)starts the server. Called on Start and Restart menu items.
	OnStart func() error
	// OnStop gracefully stops the server.
	OnStop func() error
	// OnQuit stops the server and exits the process.
	OnQuit func()
	// StatusFn returns the current daemon status text. Optional.
	StatusFn func() string
}

// Controller owns the tray menu and lifecycle transitions.
type Controller struct {
	opts Options

	mu      sync.Mutex
	running bool
	lastErr error
	started time.Time

	statusItem  *systray.MenuItem
	startItem   *systray.MenuItem
	stopItem    *systray.MenuItem
	restartItem *systray.MenuItem

	quitOnce sync.Once
	done     chan struct{}
}

// New builds a Controller from opts. Call Run to enter the tray event loop.
func New(opts Options) *Controller {
	if opts.AppName == "" {
		opts.AppName = "HyperHarness"
	}
	if opts.Tooltip == "" {
		opts.Tooltip = opts.AppName + " daemon"
	}
	if opts.Icon == nil {
		opts.Icon = DefaultIcon()
	}
	return &Controller{opts: opts, done: make(chan struct{})}
}

// Run enters the native tray loop. It blocks until Quit is called.
func (c *Controller) Run() {
	systray.Run(c.onReady, c.onExit)
	<-c.done
}

// Quit tears down the tray and invokes OnQuit once.
func (c *Controller) Quit() {
	c.quitOnce.Do(func() {
		if c.opts.OnQuit != nil {
			c.opts.OnQuit()
		}
		systray.Quit()
	})
}

// SetRunning records server state and refreshes the menu labels.
func (c *Controller) SetRunning(running bool, err error) {
	c.mu.Lock()
	c.running = running
	c.lastErr = err
	if running {
		c.started = time.Now()
	}
	c.mu.Unlock()
	c.refresh()
}

// Running reports the last known server state.
func (c *Controller) Running() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

// StatusText is the single line shown on the (disabled) status menu item.
func (c *Controller) StatusText() string {
	c.mu.Lock()
	running, lastErr, started := c.running, c.lastErr, c.started
	c.mu.Unlock()

	if c.opts.StatusFn != nil {
		if s := c.opts.StatusFn(); s != "" {
			return s
		}
	}

	name := c.opts.AppName
	addr := c.opts.Addr
	if addr == "" {
		addr = "unspecified"
	}
	ver := c.opts.Version
	if ver == "" {
		ver = "dev"
	}

	if lastErr != nil {
		return fmt.Sprintf("%s v%s @ %s — error: %v", name, ver, addr, lastErr)
	}
	if running {
		up := time.Since(started).Round(time.Second)
		return fmt.Sprintf("%s v%s @ %s — running (%s)", name, ver, addr, up)
	}
	return fmt.Sprintf("%s v%s @ %s — stopped", name, ver, addr)
}

func (c *Controller) onReady() {
	systray.SetIcon(c.opts.Icon)
	systray.SetTitle(c.opts.AppName)
	systray.SetTooltip(c.opts.Tooltip)

	c.statusItem = systray.AddMenuItem(c.StatusText(), "Daemon status")
	c.statusItem.Disable()
	systray.AddSeparator()
	c.startItem = systray.AddMenuItem("Start", "Start the daemon")
	c.stopItem = systray.AddMenuItem("Stop", "Stop the daemon")
	c.restartItem = systray.AddMenuItem("Restart", "Restart the daemon")
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Quit", "Stop the daemon and quit")

	go c.watchStart(c.startItem)
	go c.watchStop(c.stopItem)
	go c.watchRestart(c.restartItem)
	go c.watchQuit(quitItem)
	go c.refreshLoop()
	c.refresh()
}

func (c *Controller) onExit() {
	close(c.done)
}

func (c *Controller) watchStart(item *systray.MenuItem) {
	for range item.ClickedCh {
		if c.opts.OnStart == nil {
			continue
		}
		err := c.opts.OnStart()
		c.SetRunning(err == nil, err)
	}
}

func (c *Controller) watchStop(item *systray.MenuItem) {
	for range item.ClickedCh {
		if c.opts.OnStop == nil {
			continue
		}
		err := c.opts.OnStop()
		c.SetRunning(false, err)
	}
}

func (c *Controller) watchRestart(item *systray.MenuItem) {
	for range item.ClickedCh {
		if c.opts.OnStart == nil {
			continue
		}
		if c.opts.OnStop != nil {
			_ = c.opts.OnStop()
		}
		err := c.opts.OnStart()
		c.SetRunning(err == nil, err)
	}
}

func (c *Controller) watchQuit(item *systray.MenuItem) {
	for range item.ClickedCh {
		c.Quit()
		return
	}
}

func (c *Controller) refresh() {
	if c.statusItem == nil {
		return
	}
	c.statusItem.SetTitle(c.StatusText())

	// Start is only useful while stopped; Stop/Restart only while running.
	if c.running {
		c.startItem.Disable()
		c.stopItem.Enable()
		c.restartItem.Enable()
	} else {
		c.startItem.Enable()
		c.stopItem.Disable()
		c.restartItem.Disable()
	}
}

func (c *Controller) refreshLoop() {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-c.done:
			return
		case <-t.C:
			c.refresh()
		}
	}
}
