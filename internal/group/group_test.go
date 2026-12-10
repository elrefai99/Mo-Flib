package group

import "testing"

func active(g *Group) ID { id, _ := g.Active(); return id }

func TestStepWraps(t *testing.T) {
	g := New(1, 2, 3, 2)
	if g.Len() != 3 {
		t.Fatal("duplicate not ignored")
	}
	if id, _ := g.Step(-1); id != 3 {
		t.Fatal("back wrap", id)
	}
	if id, _ := g.Step(1); id != 1 {
		t.Fatal("forward wrap", id)
	}
}

func TestRemove(t *testing.T) {
	g := New(1, 2, 3)
	g.Step(1)
	g.Remove(1)
	if active(g) != 2 {
		t.Fatal("active changed", active(g))
	}
	g.Step(1)
	g.Remove(3)
	if active(g) != 2 {
		t.Fatal("last removal", active(g))
	}
	g.Remove(2)
	if _, ok := g.Step(1); ok || g.Remove(9) {
		t.Fatal("empty group")
	}
}

func TestRemoveActiveChoosesNextTab(t *testing.T) {
	g := New(1, 2, 3)
	g.Select(2)
	g.Remove(2)
	if got := active(g); got != 3 {
		t.Fatalf("active after closing selected tab = %d, want 3", got)
	}
}

func TestSelect(t *testing.T) {
	g := New(1, 2)
	if !g.Select(2) || active(g) != 2 || g.Select(7) {
		t.Fatal("select")
	}
}
