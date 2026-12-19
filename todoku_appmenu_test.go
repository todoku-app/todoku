package main

import "testing"

func TestTodokuMenuLabel(t *testing.T) {
	cases := map[string]string{
		"About todoku": "todokuについて", "Quit todoku": "todokuを終了", "Hide todoku": "todokuを隠す",
		"Hide Others": "ほかを隠す", "Edit": "編集", "Something": "Something",
	}
	for in, want := range cases {
		if got := todokuMenuLabel("todoku", in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}
