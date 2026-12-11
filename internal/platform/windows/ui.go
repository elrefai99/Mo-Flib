//go:build windows && amd64

package windows

import (
	"fmt"
	"unsafe"

	w "golang.org/x/sys/windows"
)

var (
	gdi          = w.NewLazySystemDLL("gdi32.dll")
	pRegClass    = user32.NewProc("RegisterClassExW")
	pCreate      = user32.NewProc("CreateWindowExW")
	pDestroy     = user32.NewProc("DestroyWindow")
	pDefProc     = user32.NewProc("DefWindowProcW")
	pBeginPaint  = user32.NewProc("BeginPaint")
	pEndPaint    = user32.NewProc("EndPaint")
	pInvalidate  = user32.NewProc("InvalidateRect")
	pClientRect  = user32.NewProc("GetClientRect")
	pFillRect    = user32.NewProc("FillRect")
	pDrawText    = user32.NewProc("DrawTextW")
	pDrawIcon    = user32.NewProc("DrawIconEx")
	pDpi         = user32.NewProc("GetDpiForWindow")
	pMonitor     = user32.NewProc("MonitorFromWindow")
	pMonitorInfo = user32.NewProc("GetMonitorInfoW")
	pForeground  = user32.NewProc("GetForegroundWindow")
	pPost        = user32.NewProc("PostMessageW")
	pDispatch    = user32.NewProc("DispatchMessageW")
	pBrush       = gdi.NewProc("CreateSolidBrush")
	pFont        = gdi.NewProc("CreateFontW")
	pSelect      = gdi.NewProc("SelectObject")
	pDelete      = gdi.NewProc("DeleteObject")
	pBkMode      = gdi.NewProc("SetBkMode")
	pTextColor   = gdi.NewProc("SetTextColor")
)

// Strip is a non-activating tab bar owned by this process.
type Strip struct {
	hwnd   uintptr
	scale  int32
	Tabs   func() (titles []string, icons []uintptr, active int)
	Click  func(index int)
	Middle func(index int)
	Right  func(index int)
}

var strips = map[uintptr]*Strip{}

type wndClass struct {
	size, style                        uint32
	proc                               uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	iconSm                             uintptr
}

var className, _ = w.UTF16PtrFromString("TabbyStrip")

// Init registers the strip window class. Call once.
func Init() error {
	c := wndClass{proc: w.NewCallback(stripProc), name: className}
	c.size = uint32(unsafe.Sizeof(c))
	if r, _, e := pRegClass.Call(uintptr(unsafe.Pointer(&c))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", e)
	}
	return nil
}

func NewStrip() (*Strip, error) {
	// TOOLWINDOW|NOACTIVATE, WS_POPUP
	h, _, e := pCreate.Call(0x08000080, uintptr(unsafe.Pointer(className)), 0, 0x80000000, 0, 0, 0, 0, 0, 0, 0, 0)
	if h == 0 {
		return nil, fmt.Errorf("CreateWindowEx: %w", e)
	}
	s := &Strip{hwnd: h, scale: 96}
	strips[h] = s
	return s, nil
}

func (s *Strip) Close() { delete(strips, s.hwnd); pDestroy.Call(s.hwnd) }

func (s *Strip) Hide() { pShowWindow.Call(s.hwnd, 0) }

// Place puts the strip above target's frame, just over target in z-order.
func (s *Strip) Place(target uintptr, b Rect) {
	dpi, _, _ := pDpi.Call(target)
	if dpi == 0 {
		dpi = 96
	}
	s.scale = int32(dpi)
	h := Height(target)
	after, _, _ := pGetWindow.Call(target, 3) // GW_HWNDPREV
	if after == s.hwnd {
		after, _, _ = pGetWindow.Call(s.hwnd, 3)
	}
	exStyle := int32(-20)
	if ex, _, _ := pGetWindowLongPtr.Call(after, uintptr(exStyle)); ex&8 != 0 {
		after = 0 // never become topmost
	}
	pSetWindowPos.Call(s.hwnd, after, uintptr(b.Left), uintptr(b.Top-h), uintptr(b.Right-b.Left), uintptr(h), 0x50) // NOACTIVATE|SHOWWINDOW
	pInvalidate.Call(s.hwnd, 0, 1)
}

// Height is the strip height in pixels for the target's DPI.
func Height(target uintptr) int32 {
	d, _, _ := pDpi.Call(target)
	if d == 0 {
		d = 96
	}
	return int32(26 * d / 96)
}

// Fit leaves room for the strip inside the monitor's work area.
func Fit(target uintptr, b Rect) Rect {
	mi := struct {
		size          uint32
		monitor, work Rect
		flags         uint32
	}{size: 40}
	m, _, _ := pMonitor.Call(target, 2)
	if r, _, _ := pMonitorInfo.Call(m, uintptr(unsafe.Pointer(&mi))); r != 0 {
		b.Top = max(b.Top, mi.work.Top+Height(target))
		b.Bottom = min(b.Bottom, mi.work.Bottom)
	}
	return b
}

func stripProc(h, message, wp, lp uintptr) uintptr {
	s := strips[h]
	if s != nil && s.Tabs != nil {
		switch message {
		case 0x21: // WM_MOUSEACTIVATE
			return 3 // MA_NOACTIVATE
		case 0xF: // WM_PAINT
			s.paint()
			return 0
		case 0x202, 0x208, 0x205: // left, middle, right button up
			titles, _, _ := s.Tabs()
			var r Rect
			pClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
			x := int32(int16(lp))
			y := int32(int16(lp >> 16))
			if i, closeHit := hitTab(r, len(titles), s.scale, x, y); i >= 0 {
				if message == 0x202 && closeHit {
					if s.Middle != nil {
						s.Middle(i)
					}
				} else {
					callback := map[uintptr]func(int){0x202: s.Click, 0x208: s.Middle, 0x205: s.Right}[message]
					if callback != nil {
						callback(i)
					}
				}
			}
			return 0
		}
	}
	r, _, _ := pDefProc.Call(h, message, wp, lp)
	return r
}

func (s *Strip) paint() {
	var ps [72]byte // PAINTSTRUCT
	dc, _, _ := pBeginPaint.Call(s.hwnd, uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(s.hwnd, uintptr(unsafe.Pointer(&ps)))
	var r Rect
	pClientRect.Call(s.hwnd, uintptr(unsafe.Pointer(&r)))
	titles, icons, active := s.Tabs()
	face, _ := w.UTF16PtrFromString("Segoe UI")
	size := -(r.Bottom * 7 / 16)
	font, _, _ := pFont.Call(uintptr(size), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	old, _, _ := pSelect.Call(dc, font)
	defer func() { pSelect.Call(dc, old); pDelete.Call(font) }()
	pBkMode.Call(dc, 1)
	pTextColor.Call(dc, 0xF0F0F0)
	layouts := tabLayouts(r, len(titles), s.scale)
	for i, title := range titles {
		layout := layouts[i]
		tab := layout.tab
		color := uintptr(0x262626)
		if i == active {
			color = 0x484848
		}
		b, _, _ := pBrush.Call(color)
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&tab)), b)
		pDelete.Call(b)
		if i == active {
			accent := uintptr(0x00D77800)
			b, _, _ := pBrush.Call(accent)
			underline := tab
			underline.Top = max(underline.Top, underline.Bottom-2*max(1, s.scale/96))
			pFillRect.Call(dc, uintptr(unsafe.Pointer(&underline)), b)
			pDelete.Call(b)
		}
		t, _ := w.UTF16FromString(title)
		// CENTER|SINGLELINE|VCENTER|END_ELLIPSIS|NOPREFIX
		pDrawText.Call(dc, uintptr(unsafe.Pointer(&t[0])), ^uintptr(0), uintptr(unsafe.Pointer(&layout.title)), 0x8825)
		if i < len(icons) && icons[i] != 0 {
			size := max(1, 16*s.scale/96)
			x := tab.Left + max(1, 4*s.scale/96)
			y := max(0, (tab.Bottom-size)/2)
			pDrawIcon.Call(dc, uintptr(x), uintptr(y), uintptr(size), uintptr(size), icons[i], 0, 0, 3) // DI_NORMAL
		}
		close, _ := w.UTF16FromString("x")
		pDrawText.Call(dc, uintptr(unsafe.Pointer(&close[0])), ^uintptr(0), uintptr(unsafe.Pointer(&layout.close)), 0x8825)
	}
}

type tabLayout struct{ tab, title, close Rect }

func tabLayouts(client Rect, count int, dpi int32) []tabLayout {
	if count <= 0 || client.Right <= 0 {
		return nil
	}
	if dpi <= 0 {
		dpi = 96
	}
	gap := max(1, dpi/96)
	available := max(1, client.Right-gap*int32(count-1))
	width := min(available/int32(count), int32(220)*dpi/96)
	if width < 1 {
		width = 1
	}
	total := width*int32(count) + gap*int32(count-1)
	left := max(0, (client.Right-total)/2)
	closeWidth := min(width/3, max(20, 24*dpi/96))
	out := make([]tabLayout, count)
	for i := range out {
		l := left + int32(i)*(width+gap)
		tab := Rect{l, 0, l + width, client.Bottom}
		close := Rect{tab.Right - closeWidth, 0, tab.Right, client.Bottom}
		title := Rect{tab.Left + closeWidth, 0, tab.Right - closeWidth, client.Bottom}
		out[i] = tabLayout{tab, title, close}
	}
	return out
}

func hitTab(client Rect, count int, dpi, x, y int32) (int, bool) {
	for i, l := range tabLayouts(client, count, dpi) {
		if x >= l.tab.Left && x < l.tab.Right && y >= l.tab.Top && y < l.tab.Bottom {
			return i, x >= l.close.Left
		}
	}
	return -1, false
}

func Foreground() uintptr      { h, _, _ := pForeground.Call(); return h }
func CloseWindow(h uintptr)    { pPost.Call(h, 0x10, 0, 0) } // WM_CLOSE, never kill
func Maximized(h uintptr) bool { return is(pIsZoomed, h) }

// Hidden reports minimized or cloaked (e.g. on another virtual desktop).
func Hidden(h uintptr) bool {
	var cloaked uint32
	pDwmGetWindowAttrib.Call(h, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
	return cloaked != 0 || Minimized(h)
}

func Title(h uintptr) string {
	var t [256]uint16
	pGetWindowText.Call(h, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)))
	return w.UTF16ToString(t[:])
}

type msg struct {
	hwnd           uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
}

const (
	HotkeyNext = iota + 1
	HotkeyPrev
	HotkeyClose
	HotkeyQuit
)

const (
	EventForeground = 0x3
	EventDestroy    = 0x8001
	EventShow       = 0x8002
	EventHide       = 0x8003
)

// Run pumps messages until quit. The caller must have locked the OS thread.
// Window events are queued first, so event is never re-entered.
func Run(ready func(stop func()), hotkey func(id int), event func(ev uint32, h uintptr)) error {
	// Ctrl+Alt + PageDown, PageUp, W, End
	for i, vk := range []uintptr{0x22, 0x21, 'W', 0x23} {
		if r, _, e := pRegisterHotKey.Call(0, uintptr(i+1), 0x4003, vk); r == 0 {
			return fmt.Errorf("register hotkey %d (already in use?): %w", i+1, e)
		}
	}
	tid := w.GetCurrentThreadId()
	cb := w.NewCallback(func(_, ev, h, object, child, _, _ uintptr) uintptr {
		if int32(object) == 0 && int32(child) == 0 && h != 0 {
			pPostThreadMessage.Call(uintptr(tid), 0x8000, ev, h)
		}
		return 0
	})
	for _, r := range [][2]uintptr{{0x3, 0x17}, {0x8001, 0x800C}, {0x8017, 0x8018}} {
		hook, _, e := pSetWinEventHook.Call(r[0], r[1], 0, cb, 0, 0, 2)
		if hook == 0 {
			return fmt.Errorf("SetWinEventHook: %w", e)
		}
		defer pUnhookWinEvent.Call(hook)
	}
	var m msg
	pm := uintptr(unsafe.Pointer(&m))
	ready(func() { pPostThreadMessage.Call(uintptr(tid), 0x12, 0, 0) })
	for {
		r, _, e := pGetMessage.Call(pm, 0, 0, 0)
		switch {
		case int32(r) == 0:
			return nil
		case int32(r) == -1:
			return e
		case m.message == 0x312 && m.wParam == HotkeyQuit:
			return nil
		case m.message == 0x312:
			hotkey(int(m.wParam))
		case m.message == 0x8000 && m.hwnd == 0:
			event(uint32(m.wParam), m.lParam)
		default:
			pDispatch.Call(pm)
		}
	}
}
