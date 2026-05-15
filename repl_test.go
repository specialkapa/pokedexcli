package main

import "testing"

func TestCleanInput(t *testing.T) {
	testCases := []struct {
		input string
		want  []string
	}{
		{
			input: "Hello World  ",
			want:  []string{"hello", "world"},
		},
		{
			input: " HELLO i AM Kostas",
			want:  []string{"hello", "i", "am", "kostas"},
		},
	}
	for _, tc := range testCases {
		got := cleanInput(tc.input)
		want := tc.want
		if len(got) != len(want) {
			t.Fatalf("Length of got and want should match. Got len(got): %d and len(want): %d", len(got), len(want))
		}
		for i, gotWord := range got {
			wantWord := want[i]
			if wantWord != gotWord {
				t.Fatalf("expected: %s, got %s", wantWord, gotWord)
			}
		}

	}
}
