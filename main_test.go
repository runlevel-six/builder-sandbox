package main

import "testing"

func TestGreeting(t *testing.T) {
	if got := greeting("world"); got != "hello, world" {
		t.Errorf("greeting: %q", got)
	}
}

func TestFarewell(t *testing.T) {
	if got := farewell("world"); got != "goodbye, world" {
		t.Errorf("farewell: %q", got)
	}
}

func TestShout(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"world", "world", "HELLO, WORLD"},
		{"mixed case", "Go", "HELLO, GO"},
		{"empty", "", "HELLO, WORLD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shout(tt.in); got != tt.want {
				t.Errorf("shout(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
