//go:build windows && amd64

// Package windows wraps the Win32 calls used by the prototype.
package windows

import (
	"fmt"
	"path/filepath"
	"unsafe"

	w "golang.org/x/sys/windows"
)

var (
	user32 = w.NewLazySystemDLL("user32.dll")
	dwm    = w.NewLazySystemDLL("dwmapi.dll")

	pGetWindowText      = user32.NewProc("GetWindowTextW")
	pGetWindow          = user32.NewProc("GetWindow")
	pGetWindowLongPtr   = user32.NewProc("GetWindowLongPtrW")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pGetPlacement       = user32.NewProc("GetWindowPlacement")
	pSetPlacement       = user32.NewProc("SetWindowPlacement")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pShowWindow         = user32.NewProc("ShowWindow")
	pIsWindow           = user32.NewProc("IsWindow")
	pIsWindowVisible    = user32.NewProc("IsWindowVisible")
	pGetClassLongPtr    = user32.NewProc("GetClassLongPtrW")
	pSetForeground      = user32.NewProc("SetForegroundWindow")
	pIsIconic           = user32.NewProc("IsIconic")
	pIsZoomed           = user32.NewProc("IsZoomed")
	pIsHung             = user32.NewProc("IsHungAppWindow")
	pSetDpiContext      = user32.NewProc("SetProcessDpiAwarenessContext")
	pRegisterHotKey     = user32.NewProc("RegisterHotKey")
	pGetMessage         = user32.NewProc("GetMessageW")
	pPostThreadMessage  = user32.NewProc("PostThreadMessageW")
	pSetWinEventHook    = user32.NewProc("SetWinEventHook")
	pUnhookWinEvent     = user32.NewProc("UnhookWinEvent")
	pDwmGetWindowAttrib = dwm.NewProc("DwmGetWindowAttribute")
)

type Rect struct{ Left, Top, Right, Bottom int32 }

type Placement struct {
	length, flags, showCmd uint32
	min, max               struct{ x, y int32 }
	normal                 Rect
}

type Window struct {
	HWND       uintptr
	PID        uint32
	Exe, Title string
}

// SetDPIAware selects per-monitor v2 so all coordinates are physical pixels.
func SetDPIAware() { pSetDpiContext.Call(^uintptr(3)) }

// List returns visible, unowned, non-tool, uncloaked top-level windows.
// Cloaked windows include those on other virtual desktops.
func List() ([]Window, error) {
	var out []Window
	cb := w.NewCallback(func(h w.HWND, _ uintptr) uintptr {
		hw := uintptr(h)
		exStyle := int32(-20)
		owner, _, _ := pGetWindow.Call(hw, 4)
		ex, _, _ := pGetWindowLongPtr.Call(hw, uintptr(exStyle))
		var cloaked uint32
		pDwmGetWindowAttrib.Call(hw, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
		if !w.IsWindowVisible(h) || owner != 0 || ex&0x80 != 0 || cloaked != 0 {
			return 1
		}
		var title [512]uint16
		n, _, _ := pGetWindowText.Call(hw, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
		var pid uint32
		w.GetWindowThreadProcessId(h, &pid)
		if n == 0 || w.UTF16ToString(title[:n]) == "Program Manager" || pid == w.GetCurrentProcessId() {
			return 1
		}
		out = append(out, Window{hw, pid, exeName(pid), w.UTF16ToString(title[:n])})
		return 1
	})
	err := w.EnumWindows(cb, nil)
	return out, err
}

func exeName(pid uint32) string {
	p, err := w.OpenProcess(w.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "?"
	}
	defer w.CloseHandle(p)
	var buf [1024]uint16
	n := uint32(len(buf))
	if w.QueryFullProcessImageName(p, 0, &buf[0], &n) != nil {
		return "?"
	}
	return filepath.Base(w.UTF16ToString(buf[:n]))
}

func is(p *w.LazyProc, h uintptr) bool { r, _, _ := p.Call(h); return r != 0 }

func Minimized(h uintptr) bool { return is(pIsIconic, h) }

// Icon returns the small class icon for a window, when it provides one.
func Icon(h uintptr) uintptr {
	icon, _, _ := pGetClassLongPtr.Call(h, ^uintptr(33)) // GCLP_HICONSM
	return icon
}

func Save(h uintptr) (Placement, error) {
	p := Placement{length: uint32(unsafe.Sizeof(Placement{}))}
	if r, _, err := pGetPlacement.Call(h, uintptr(unsafe.Pointer(&p))); r == 0 {
		return p, err
	}
	return p, nil
}

func Restore(h uintptr, p Placement) {
	if is(pIsWindow, h) && !is(pIsHung, h) {
		pSetPlacement.Call(h, uintptr(unsafe.Pointer(&p)))
	}
}

// Hide hides a grouped window without changing its placement or activating another window.
func Hide(h uintptr) error {
	if !is(pIsWindow, h) {
		return fmt.Errorf("window %#x no longer exists", h)
	}
	if is(pIsHung, h) {
		return fmt.Errorf("window %#x is not responding", h)
	}
	pShowWindow.Call(h, 0) // SW_HIDE
	return nil
}

func rects(h uintptr) (outer, visible Rect, err error) {
	if r, _, e := pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&outer))); r == 0 {
		return outer, visible, e
	}
	hr, _, _ := pDwmGetWindowAttrib.Call(h, 9, uintptr(unsafe.Pointer(&visible)), unsafe.Sizeof(visible))
	if hr != 0 {
		visible = outer
	}
	return outer, visible, nil
}

// Bounds returns the visible frame, excluding invisible resize borders.
func Bounds(h uintptr) (Rect, error) {
	_, v, err := rects(h)
	return v, err
}

// Show puts a window's visible frame at target, raises it and focuses it.
func Show(h uintptr, target Rect) error {
	if !is(pIsWindow, h) {
		return fmt.Errorf("window %#x no longer exists", h)
	}
	if is(pIsHung, h) {
		return fmt.Errorf("window %#x is not responding", h)
	}
	if Minimized(h) || is(pIsZoomed, h) || !is(pIsWindowVisible, h) {
		pShowWindow.Call(h, 9) // SW_RESTORE
	}
	o, v, err := rects(h)
	if err != nil {
		return err
	}
	x := target.Left - (v.Left - o.Left)
	y := target.Top - (v.Top - o.Top)
	cx := target.Right + (o.Right - v.Right) - x
	cy := target.Bottom + (o.Bottom - v.Bottom) - y
	if r, _, e := pSetWindowPos.Call(h, 0, uintptr(x), uintptr(y), uintptr(cx), uintptr(cy), 0x10); r == 0 { // SWP_NOACTIVATE
		return fmt.Errorf("SetWindowPos %#x (elevated app?): %w", h, e)
	}
	if r, _, _ := pSetForeground.Call(h); r == 0 {
		return fmt.Errorf("Windows refused to focus %#x", h)
	}
	return nil
}
