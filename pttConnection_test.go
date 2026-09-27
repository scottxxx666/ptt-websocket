package main

import "testing"

func TestInSyncOutput(t *testing.T) {
	cases := []struct {
		name string
		data string
		want bool
	}{
		{"no markers", "hello world", false},
		{"closed block", "before\x1B[?2026hmid\x1B[?2026lafter", false},
		{"unclosed block", "before\x1B[?2026hmid", true},
		{"end without start", "\x1B[?2026lafter", false},
		{"reopened after close", "\x1B[?2026h a \x1B[?2026l b \x1B[?2026h c", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := inSyncOutput([]byte(c.data)); got != c.want {
				t.Errorf("inSyncOutput(%q) = %v, want %v", c.data, got, c.want)
			}
		})
	}
}

func TestCleanDataStripsSyncOutputMarkers(t *testing.T) {
	data := []byte("A\x1B[?2026hB\x1B[?2026lC")
	got := string(cleanData(data))
	want := "ABC"
	if got != want {
		t.Errorf("cleanData(%q) = %q, want %q", data, got, want)
	}
}
