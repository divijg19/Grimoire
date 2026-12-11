package ui

import (
	"reflect"
	"testing"
)

func TestSplitArgs(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{`use healing_potion`, []string{"use", "healing_potion"}},
		{`use "Healing Potion"`, []string{"use", "Healing Potion"}},
		{`use 'iron sword'`, []string{"use", "iron sword"}},
		{`travel Whispering\ Woods`, []string{"travel", "Whispering Woods"}},
		{`set meta.location whispering_woods`, []string{"set", "meta.location", "whispering_woods"}},
		{``, nil},
		{`   `, nil},
		{`""`, []string{""}},
	}
	for _, tc := range cases {
		if got := SplitArgs(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("SplitArgs(%q) = %#v, want %#v", tc.in, got, tc.want)
		}
	}
}

func TestNameArg(t *testing.T) {
	if got := NameArg([]string{"Healing", "Potion"}); got != "Healing Potion" {
		t.Fatalf("NameArg = %q", got)
	}
	if got := NameArg(nil); got != "" {
		t.Fatalf("NameArg(nil) = %q", got)
	}
}
