package rules

import "testing"

func TestKey(t *testing.T) {
	r, err := Load("does-not-exist.json")
	if err != nil {
		t.Fatal(err)
	}
	if k, ok := r.Key("CODE.EXE"); !ok || k != "code.exe" {
		t.Fatal("match", k, ok)
	}
	if _, ok := r.Key("notepad.exe"); ok {
		t.Fatal("unexpected match")
	}
}
