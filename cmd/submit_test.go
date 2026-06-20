package cmd

import (
	"reflect"
	"testing"
)

func TestNumberFromURL(t *testing.T) {
	cases := map[string]int{
		"https://github.com/o/r/pull/123": 123,
		"https://github.com/o/r/pull/7":   7,
		"":                                0,
		"nonsense":                        0,
	}
	for url, want := range cases {
		if got := numberFromURL(url); got != want {
			t.Errorf("numberFromURL(%q) = %d, want %d", url, got, want)
		}
	}
}

func TestSubmitGuards(t *testing.T) {
	chdirTestRepo(t) // on main (trunk), no origin

	if _, err := run("submit"); err == nil {
		t.Error("submit on trunk should error")
	}

	gitDo(t, "switch", "-c", "loose", "main") // untracked branch
	if _, err := run("submit"); err == nil {
		t.Error("submit on an untracked branch should error")
	}
}

func TestReversed(t *testing.T) {
	if got := reversed([]string{"a", "b", "c"}); !reflect.DeepEqual(got, []string{"c", "b", "a"}) {
		t.Errorf("reversed = %v", got)
	}
	if got := reversed(nil); len(got) != 0 {
		t.Errorf("reversed(nil) = %v, want empty", got)
	}
}
