package message

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"testing"
)

// Not registered with Define: these are not in the screen's catalog.
var (
	tooLong = Kind{"nameTooLong", "name longer than {max} characters"}
	notSent = Kind{"emailNotSent", "the e-mail didn't go: {reason}"}
	many    = Kind{"cameraRejected", "{problems}"}
	choice  = Kind{"valueUnknown", `{field} "{value}" not accepted: use {accepted}`}
)

func TestTextAndJSON(t *testing.T) {
	long := tooLong.With(Params{"max": 60})
	refused := notSent.With(Params{"reason": From(errors.New("535 no"))})
	cases := map[string]struct {
		m          *Message
		text, json string
	}{
		"one value": {long, "name longer than 60 characters",
			`{"error":"name longer than 60 characters","code":"nameTooLong","params":{"max":60}}`},
		// Somebody else's text goes inside without a code.
		"a reason": {refused, "the e-mail didn't go: 535 no",
			`{"error":"the e-mail didn't go: 535 no","code":"emailNotSent","params":{"reason":{"error":"535 no"}}}`},
		"a list of messages": {many.With(Params{"problems": []*Message{long, refused}}),
			"name longer than 60 characters; the e-mail didn't go: 535 no", ""},
		// A brace in a value is not a parameter.
		"options": {choice.With(Params{"field": "audio", "value": "{field}", "accepted": []string{"none", "flac", "aac"}}),
			`audio "{field}" not accepted: use none, flac or aac`, ""},
	}
	for name, c := range cases {
		if c.m.Error() != c.text {
			t.Errorf("%s: %q, expected %q", name, c.m.Error(), c.text)
		}
		b, err := json.Marshal(c.m)
		if err != nil {
			t.Fatal(err)
		}
		if c.json != "" && string(b) != c.json {
			t.Errorf("%s: %s, expected %s", name, b, c.json)
		}
	}
}

// TestFrom: a message stays as it is, also inside an error type that embeds
// it; an error that wraps it keeps the whole text, and loses the code.
func TestFrom(t *testing.T) {
	m := tooLong.With(Params{"max": 60})
	type validation struct{ *Message }
	if got := From(validation{m}); got != m {
		t.Errorf("embedded: %v, expected the message itself", got)
	}
	if got := From(fmt.Errorf("camera #1: %w", m)); got.Code != "" || got.Text != "camera #1: "+m.Text {
		t.Errorf("wrapped: %+v", got)
	}
	if From(nil) != nil {
		t.Error("nil became a message")
	}
}

func TestBecause(t *testing.T) {
	m := notSent.With(Params{"reason": From(io.EOF)})
	if !errors.Is(m.Because(io.EOF), io.EOF) || errors.Is(m, io.EOF) {
		t.Error("the cause should be only in the copy")
	}
}

func TestDefineRefusesRepeatedCode(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("the second Define with the same code went through")
		}
		kinds = nil
	}()
	Define("same", "a")
	Define("same", "b")
}
