package api

import (
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/mhagnumdw/dwnvr/internal/language"
	"github.com/mhagnumdw/dwnvr/internal/message"
)

// TestEveryMessageIsTranslated compares the messages the server defines with
// the `server` section of the screen's catalog: the same codes, each one with
// the same parameters. The Portuguese catalog is enough, because TypeScript
// makes the others follow it. A code missing there would reach the screen in
// English, and nobody would notice.
//
// It lives here because this package imports every other one that defines a
// message.
func TestEveryMessageIsTranslated(t *testing.T) {
	b, err := os.ReadFile("../../web/src/lib/i18n/pt-BR.ts")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(b), "\n  server: {\n")
	if !ok {
		t.Fatal("no `server` section in the catalog")
	}
	section, _, _ = strings.Cut(section, "\n  },\n")

	// An entry is `code: 'text'` or `code: ({ a, b }: {...}) =>`, and prettier
	// may break the parameters into lines.
	entry := regexp.MustCompile(`(?m)^    (\w+):\s*(?:\(\{([^}]*)\})?`)
	names := regexp.MustCompile(`\w+`)
	translated := map[string][]string{}
	for _, m := range entry.FindAllStringSubmatch(section, -1) {
		params := names.FindAllString(m[2], -1)
		slices.Sort(params)
		translated[m[1]] = params
	}

	placeholder := regexp.MustCompile(`\{(\w+)\}`)
	for _, k := range message.Kinds() {
		var params []string
		for _, m := range placeholder.FindAllStringSubmatch(k.Text, -1) {
			params = append(params, m[1])
		}
		slices.Sort(params)
		params = slices.Compact(params)
		inCatalog, ok := translated[k.Code]
		switch {
		case !ok:
			t.Errorf("%s: not in the catalog", k.Code)
		case !slices.Equal(params, inCatalog):
			t.Errorf("%s: parameters %v, and %v in the catalog", k.Code, params, inCatalog)
		}
		delete(translated, k.Code)
	}
	for _, code := range slices.Sorted(maps.Keys(translated)) {
		t.Errorf("%s: in the catalog, but the server doesn't have it", code)
	}
}

// TestLanguagesMatchTheScreen compares the languages a person can choose with
// the ones the screen has: one missing here would be a button that always
// fails.
func TestLanguagesMatchTheScreen(t *testing.T) {
	b, err := os.ReadFile("../../web/src/lib/i18n/language.ts")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`LANGUAGES: readonly Language\[\] = \[([^\]]*)\]`).FindSubmatch(b)
	if m == nil {
		t.Fatal("no LANGUAGES in language.ts")
	}
	var screen []string
	for _, l := range regexp.MustCompile(`'([^']+)'`).FindAllSubmatch(m[1], -1) {
		screen = append(screen, string(l[1]))
	}
	if !slices.Equal(screen, language.Known) {
		t.Errorf("the screen has %v, and the server accepts %v", screen, language.Known)
	}
}
