package notes

import (
	"encoding/json"
	"testing"
)

func TestListEmptyIsJSONArray(t *testing.T) {
	b, err := json.Marshal(NewStore().List("nobody"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "[]" {
		t.Fatalf("got %s, want []", b)
	}
}

func TestListNewestFirstAndPerOwner(t *testing.T) {
	s := NewStore()
	s.Add("a", "first")
	s.Add("b", "other")
	s.Add("a", "second")
	got := s.List("a")
	if len(got) != 2 || got[0].Text != "second" || got[1].Text != "first" {
		t.Fatalf("unexpected notes: %+v", got)
	}
}
