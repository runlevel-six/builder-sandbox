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
