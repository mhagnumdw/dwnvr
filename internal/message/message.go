// Package message is what the server says to whoever is on the screen: a code,
// its parameters and the text in English.
//
// The server has no language. The screen translates by the code, with the
// texts of web/src/lib/i18n, and the English text is for whoever calls the API
// directly, for the log, and for a code the screen doesn't know yet.
//
// Each package defines its own messages, in its messages.go, and
// TestEveryMessageIsTranslated (internal/api) checks that each one is in the
// screen's catalog, with the same parameters.
package message

import (
	"fmt"
	"slices"
	"strings"
)

// Params are the values of a message, by name. A value that is itself a
// *Message, or a list of them, is translated by the screen before it goes into
// the sentence.
type Params map[string]any

// Message is one thing said to the screen. In the JSON it is an object of its
// own, or goes embedded in the one it explains, next to the other fields.
//
// Code is empty in what somebody else wrote, like the answer of the e-mail
// server or a network error: the screen shows Text as it came.
type Message struct {
	Text   string `json:"error"`
	Code   string `json:"code,omitempty"`
	Params Params `json:"params,omitempty"`

	cause error
}

// Error is the English text. It accepts nil because a struct that embeds a
// *Message inherits the method, and fmt calls it when printing the struct.
func (m *Message) Error() string {
	if m == nil {
		return ""
	}
	return m.Text
}

// Unwrap is the error the message came from (see Because), or nil.
func (m *Message) Unwrap() error {
	if m == nil {
		return nil
	}
	return m.cause
}

// Coded returns the message itself. It is what From looks for, and an error
// type that embeds a *Message inherits it.
func (m *Message) Coded() *Message { return m }

// Because returns the message holding the error it came from, for errors.Is
// and errors.As. The cause doesn't go into the JSON.
func (m *Message) Because(err error) *Message {
	c := *m
	c.cause = err
	return &c
}

// From is the error as a message: the one it already is, or, for an error that
// came from somewhere else, its text without a code. An error that only wraps a
// message counts as somebody else's, because what was put around it would be
// lost.
func From(err error) *Message {
	if err == nil {
		return nil
	}
	if c, ok := err.(interface{ Coded() *Message }); ok {
		return c.Coded()
	}
	return &Message{Text: err.Error(), cause: err}
}

// Kind is a message before its values: the code and the English text, with
// each parameter in braces, like "username longer than {max} characters".
type Kind struct {
	Code string
	Text string
}

// Plain is a message without a code, already written: what never reaches the
// screen, only the log.
func Plain(text string) *Message { return &Message{Text: text} }

// kinds are all the ones defined, for the test that compares them with the
// screen's catalog.
var kinds []Kind

// Define registers a message. It is called in the declaration of a package
// variable, so a repeated code panics at startup, and in any test.
func Define(code, text string) Kind {
	if slices.ContainsFunc(kinds, func(k Kind) bool { return k.Code == code }) {
		panic("message code defined twice: " + code)
	}
	k := Kind{Code: code, Text: text}
	kinds = append(kinds, k)
	return k
}

// Kinds returns every message defined by the packages of the binary.
func Kinds() []Kind { return slices.Clone(kinds) }

// New is the message of a Kind without parameters.
func (k Kind) New() *Message { return k.With(nil) }

// With fills in the parameters. The names are the ones in braces in the text.
func (k Kind) With(p Params) *Message {
	pairs := make([]string, 0, 2*len(p))
	for name, v := range p {
		pairs = append(pairs, "{"+name+"}", textOf(v))
	}
	return &Message{Text: strings.NewReplacer(pairs...).Replace(k.Text), Code: k.Code, Params: p}
}

// textOf writes a value inside the English sentence. A list of values reads as
// the options to pick from ("a, b or c"); a list of messages goes separated by
// "; ", because its items are whole sentences.
func textOf(v any) string {
	switch v := v.(type) {
	case []string:
		if len(v) < 2 {
			return strings.Join(v, "")
		}
		return strings.Join(v[:len(v)-1], ", ") + " or " + v[len(v)-1]
	case []*Message:
		texts := make([]string, len(v))
		for i, m := range v {
			texts[i] = m.Text
		}
		return strings.Join(texts, "; ")
	}
	return fmt.Sprint(v)
}
