//go:build windows && amd64

package windows

import "testing"

func TestTabLayoutKeepsTitlesCenteredAndCloseTargetsAtRight(t *testing.T) {
	client := Rect{Right: 1000, Bottom: 26}
	layouts := tabLayouts(client, 3, 96)
	if len(layouts) != 3 {
		t.Fatalf("got %d tab layouts, want 3", len(layouts))
	}
	for i, layout := range layouts {
		width := layout.tab.Right - layout.tab.Left
		if width > 220 {
			t.Errorf("tab %d width = %d, want at most 220", i, width)
		}
		if titleCenter := layout.title.Left + (layout.title.Right-layout.title.Left)/2; titleCenter != layout.tab.Left+width/2 {
			t.Errorf("tab %d title center = %d, want %d", i, titleCenter, layout.tab.Left+width/2)
		}
		closeX := layout.close.Left + (layout.close.Right-layout.close.Left)/2
		if hit, closeHit := hitTab(client, len(layouts), 96, closeX, 13); hit != i || !closeHit {
			t.Errorf("close hit = (%d, %t), want (%d, true)", hit, closeHit, i)
		}
		titleX := layout.title.Left + (layout.title.Right-layout.title.Left)/2
		if hit, closeHit := hitTab(client, len(layouts), 96, titleX, 13); hit != i || closeHit {
			t.Errorf("title hit = (%d, %t), want (%d, false)", hit, closeHit, i)
		}
	}
}

func TestTabLayoutScalesWidthWithDPI(t *testing.T) {
	layouts := tabLayouts(Rect{Right: 1600, Bottom: 39}, 4, 144)
	if got := layouts[0].tab.Right - layouts[0].tab.Left; got != 330 {
		t.Fatalf("scaled tab width = %d, want 330", got)
	}
}
