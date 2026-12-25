package language

import (
	"slices"
	"testing"
)

// TestDefaultIsKnown: the default is what stands in for everything else.
func TestDefaultIsKnown(t *testing.T) {
	if OrEmpty(Default) != Default {
		t.Errorf("%q isn't in %v", Default, Known)
	}
	for _, l := range []string{"", "pt", "en-us", "fr-FR"} {
		if got := OrEmpty(l); got != "" {
			t.Errorf("%q accepted as %q", l, got)
		}
	}
}

// TestTexts: the language asked for, or the default's; and Missing finds the
// language, the text and the array item left out.
func TestTexts(t *testing.T) {
	type texts struct {
		hello string
		days  [2]string
		bye   func() string
	}
	bye := func() string { return "" }
	full := Texts[texts]{
		"pt-BR": {"olá", [2]string{"domingo", "segunda"}, bye},
		"en-US": {"hello", [2]string{"Sunday", "Monday"}, bye},
	}
	if m := full.Missing(); len(m) > 0 {
		t.Errorf("complete, and missing %v", m)
	}
	for l, want := range map[string]string{"pt-BR": "olá", "en-US": "hello", "": "olá", "fr-FR": "olá"} {
		if got := full.In(l).hello; got != want {
			t.Errorf("%q: %q, expected %q", l, got, want)
		}
	}
	holes := Texts[texts]{"en-US": {hello: "hello", days: [2]string{"Sunday"}}, "fr-FR": {}}
	want := []string{"pt-BR", "en-US.days[1]", "en-US.bye", "fr-FR isn't a known language"}
	if got := holes.Missing(); !slices.Equal(got, want) {
		t.Errorf("missing %q, expected %q", got, want)
	}
}
