// Package group holds tab-group state. It has no OS or UI dependencies.
// A Group is not safe for concurrent use; one goroutine must own it.
package group

import "slices"

type ID uintptr

type Group struct {
	ids    []ID
	active int
}

// New builds a group, ignoring duplicate IDs.
func New(ids ...ID) *Group {
	g := &Group{}
	for _, id := range ids {
		g.Add(id)
	}
	return g
}

// Add appends a tab without changing the active one.
func (g *Group) Add(id ID) {
	if !slices.Contains(g.ids, id) {
		g.ids = append(g.ids, id)
	}
}

// Select makes id the active tab if it is a member.
func (g *Group) Select(id ID) bool {
	i := slices.Index(g.ids, id)
	if i >= 0 {
		g.active = i
	}
	return i >= 0
}

// IDs returns the tabs in order.
func (g *Group) IDs() []ID { return slices.Clone(g.ids) }

func (g *Group) Len() int { return len(g.ids) }

func (g *Group) Active() (ID, bool) {
	if len(g.ids) == 0 {
		return 0, false
	}
	return g.ids[g.active], true
}

// Step moves the active tab by delta, wrapping at both ends.
func (g *Group) Step(delta int) (ID, bool) {
	if n := len(g.ids); n > 0 {
		g.active = ((g.active+delta)%n + n) % n
	}
	return g.Active()
}

// Remove drops a window. The active tab stays the same unless it was removed.
func (g *Group) Remove(id ID) bool {
	i := slices.Index(g.ids, id)
	if i < 0 {
		return false
	}
	g.ids = slices.Delete(g.ids, i, i+1)
	if i < g.active || (g.active == len(g.ids) && g.active > 0) {
		g.active--
	}
	return true
}
