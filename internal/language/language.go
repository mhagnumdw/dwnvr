// Package language is the list of the languages dwnvr has, and the texts the
// server writes in more than one of them, which are the ones of the e-mails.
//
// What the server says to the screen isn't here: it goes out as a code, and the
// screen translates it (see package message). An e-mail has no screen to
// translate it, so its texts live in Go, in the texts.go of the package that
// writes it.
package language

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
)

// Known are the languages a person can choose, and the ones accepted in the
// `language` of dwnvr.yaml, with the names the screen gives them: LANGUAGES, in
// web/src/lib/i18n/language.ts, is the same list (TestLanguagesMatchTheScreen,
// in internal/api, checks it).
var Known = []string{"pt-BR", "en-US"}

// Default is the language of an installation that doesn't write one in
// dwnvr.yaml.
const Default = "pt-BR"

// OrEmpty is the language, if it's one of Known, or empty: one written wrong by
// hand in a file counts as not chosen.
func OrEmpty(l string) string {
	if slices.Contains(Known, l) {
		return l
	}
	return ""
}

// Texts are the texts of something written in every language, by language. T is
// a struct with one field per text; a text with a name or a number in it is a
// function, so each language orders the words and picks the plural its own way.
// A new language is one more entry.
type Texts[T any] map[string]T

// In returns the texts in the language, or in Default for one it doesn't have.
func (t Texts[T]) In(l string) T {
	if v, ok := t[l]; ok {
		return v
	}
	return t[Default]
}

// Missing says which languages and which texts were left out. It's for the test
// of each package that has Texts: the compiler doesn't complain about a field
// left out of a struct.
func (t Texts[T]) Missing() []string {
	var missing []string
	for _, l := range Known {
		v, ok := t[l]
		if !ok {
			missing = append(missing, l)
			continue
		}
		missing = append(missing, empty(l, reflect.ValueOf(v))...)
	}
	for _, l := range slices.Sorted(maps.Keys(t)) {
		if !slices.Contains(Known, l) {
			missing = append(missing, l+" isn't a known language")
		}
	}
	return missing
}

// empty returns the path of every zero value inside v, going into structs and
// arrays.
func empty(path string, v reflect.Value) []string {
	var paths []string
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			paths = append(paths, empty(path+"."+v.Type().Field(i).Name, v.Field(i))...)
		}
	case reflect.Array:
		for i := range v.Len() {
			paths = append(paths, empty(fmt.Sprintf("%s[%d]", path, i), v.Index(i))...)
		}
	default:
		if v.IsZero() {
			paths = append(paths, path)
		}
	}
	return paths
}
