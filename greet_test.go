package main

import "testing"

func TestGreet(t *testing.T) {
	got := Greet("John")
	want := "Hello, John"

	if got != want {
		t.Errorf("got %q want %q", got, want) // %q is a verb for strings
	}
}
