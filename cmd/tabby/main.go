//go:build windows && amd64

package main

import (
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"strconv"

	"github.com/elrefai99/Mo-Flib/internal/group"
	win "github.com/elrefai99/Mo-Flib/internal/platform/windows"
	"github.com/elrefai99/Mo-Flib/internal/rules"
)

type tabs struct {
	key    string
	g      *group.Group
	strip  *win.Strip
	bounds win.Rect
}

type app struct {
	rules    rules.Rules
	groups   map[string]*tabs
	member   map[uintptr]*tabs
	saved    map[uintptr]win.Placement
	detached map[uintptr]bool
}

func main() {
	runtime.LockOSThread()
	win.SetDPIAware()
	if err := run(); err != nil {
		slog.Error("moFilb", "err", err)
		os.Exit(1)
	}
}

func run() error {
	r, err := rules.Load("moFilb.json")
	if err != nil {
		return err
	}
	if err := win.Init(); err != nil {
		return err
	}
	a := &app{r, map[string]*tabs{}, map[uintptr]*tabs{}, map[uintptr]win.Placement{}, map[uintptr]bool{}}
	defer func() {
		for h, p := range a.saved {
			win.Restore(h, p)
		}
	}()
	// Handles given on the command line form a manual, mixed-app group.
	list, err := win.List()
	if err != nil {
		return err
	}
	for _, arg := range os.Args[1:] {
		h, _ := strconv.ParseUint(arg, 0, 64)
		found := false
		for _, w := range list {
			if w.HWND == uintptr(h) {
				a.add("manual", w.HWND)
				found = true
			}
		}
		if !found {
			slog.Warn("not a listed window", "arg", arg)
		}
	}
	a.scan()
	for _, w := range list {
		slog.Info("window", "hwnd", w.HWND, "exe", w.Exe, "title", w.Title)
	}
	return win.Run(
		func(stop func()) {
			c := make(chan os.Signal, 1)
			signal.Notify(c, os.Interrupt)
			go func() { <-c; stop() }()
			slog.Info("running: Ctrl+Alt+PageDown/PageUp switch, Ctrl+Alt+W close, Ctrl+Alt+End quit")
		},
		a.hotkey, a.event)
}

func (a *app) scan() {
	list, err := win.List()
	if err != nil {
		slog.Warn("scan", "err", err)
		return
	}
	for _, w := range list {
		if key, ok := a.rules.Key(w.Exe); ok {
			a.add(key, w.HWND)
		}
	}
}

func (a *app) add(key string, h uintptr) {
	if a.member[h] != nil || a.detached[h] || win.Minimized(h) {
		return
	}
	p, err := win.Save(h)
	if err != nil {
		return
	}
	t := a.groups[key]
	if t == nil {
		b, err := win.Bounds(h)
		if err != nil {
			return
		}
		strip, err := win.NewStrip()
		if err != nil {
			slog.Error("strip", "err", err)
			return
		}
		t = &tabs{key: key, g: group.New(), strip: strip, bounds: b}
		strip.Tabs = func() (titles []string, icons []uintptr, active int) {
			current, _ := t.g.Active()
			for i, id := range t.g.IDs() {
				titles = append(titles, win.Title(uintptr(id)))
				icons = append(icons, win.Icon(uintptr(id)))
				if id == current {
					active = i
				}
			}
			return
		}
		strip.Click = func(i int) { a.show(t, t.g.IDs()[i]) }
		strip.Middle = func(i int) { win.CloseWindow(uintptr(t.g.IDs()[i])) }
		strip.Right = func(i int) { a.detach(uintptr(t.g.IDs()[i])) }
		a.groups[key] = t
	}
	a.saved[h], a.member[h] = p, t
	t.g.Add(group.ID(h))
	if t.g.Len() > 1 {
		if err := win.Hide(h); err != nil {
			slog.Warn("hide new tab", "hwnd", h, "err", err)
		}
	}
	a.sync(t)
}

// sync places or hides the strip to match the active window.
func (a *app) sync(t *tabs) {
	id, ok := t.g.Active()
	h := uintptr(id)
	if !ok || t.g.Len() < 2 || win.Hidden(h) {
		t.strip.Hide()
		return
	}
	b, err := win.Bounds(h)
	if err != nil {
		return
	}
	fitted := win.Fit(h, b)
	if (win.Maximized(h) || fitted != b) && win.Foreground() == h {
		if err := win.Show(h, fitted); err != nil {
			slog.Warn("fit", "err", err)
		}
	}
	t.bounds = fitted
	t.strip.Place(h, fitted)
}

func (a *app) show(t *tabs, id group.ID) {
	if !t.g.Select(id) {
		return
	}
	for _, other := range t.g.IDs() {
		if other == id {
			continue
		}
		if err := win.Hide(uintptr(other)); err != nil {
			slog.Warn("hide inactive tab", "hwnd", other, "err", err)
		}
	}
	if err := win.Show(uintptr(id), t.bounds); err != nil {
		slog.Warn("switch", "err", err)
	}
	a.sync(t)
}

// drop forgets a window and removes its group if empty.
func (a *app) drop(h uintptr) {
	t := a.member[h]
	if t == nil {
		return
	}
	active, _ := t.g.Active()
	delete(a.member, h)
	delete(a.saved, h)
	t.g.Remove(group.ID(h))
	if t.g.Len() == 0 {
		t.strip.Close()
		delete(a.groups, t.key)
		return
	}
	if active == group.ID(h) {
		if next, ok := t.g.Active(); ok {
			a.show(t, next)
			return
		}
	}
	a.sync(t)
}

func (a *app) detach(h uintptr) {
	p, ok := a.saved[h]
	a.detached[h] = true
	a.drop(h)
	if ok {
		win.Restore(h, p)
	}
}

func (a *app) hotkey(id int) {
	h := win.Foreground()
	t := a.member[h]
	if t == nil {
		return
	}
	t.g.Select(group.ID(h))
	if id == win.HotkeyClose {
		win.CloseWindow(h)
		return
	}
	delta := 1
	if id == win.HotkeyPrev {
		delta = -1
	}
	next, _ := t.g.Step(delta)
	a.show(t, next)
}

func (a *app) event(ev uint32, h uintptr) {
	switch ev {
	case win.EventDestroy:
		delete(a.detached, h)
		a.drop(h)
		return
	case win.EventHide:
		// Hiding is part of tab switching and minimizing; only destroy removes a tab.
		if t := a.member[h]; t != nil {
			a.sync(t)
		}
		return
	case win.EventShow:
		a.scan()
		if t := a.member[h]; t != nil {
			a.sync(t)
		}
	case win.EventForeground:
		// WinEvent callbacks are queued. Ignore stale foreground notifications.
		if win.Foreground() != h {
			return
		}
		a.scan()
		if t := a.member[h]; t != nil {
			if id, _ := t.g.Active(); id != group.ID(h) {
				a.show(t, group.ID(h))
				return
			}
		}
	}
	if t := a.member[h]; t != nil {
		a.sync(t) // moved, minimized, cloaked or retitled
	}
}
