package main

import "testing"

// helper: assert token text matches source slice.
func assertText(t *testing.T, src string, idx int, want string) {
	t.Helper()
	toks := tokenize(t, src)
	if idx >= len(toks) {
		t.Fatalf("no token at index %d", idx)
	}
	tok := toks[idx]
	got := src[tok.Pos : tok.Pos+tok.Len]
	if got != want {
		t.Errorf("token[%d] text: got %q, want %q", idx, got, want)
	}
}
