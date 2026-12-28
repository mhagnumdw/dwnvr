package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"

	"go.yaml.in/yaml/v3"

	"github.com/mhagnumdw/dwnvr/internal/language"
	"github.com/mhagnumdw/dwnvr/internal/message"
)

// setting is an option of dwnvr.yaml that the Settings screen also changes. A
// new one is one more entry in settings, and a line in the screen.
type setting struct {
	// name is the option as written in dwnvr.yaml, like "storage.minFreeMB". It
	// is the key in settings.json and in the API too.
	name string
	// get reads the option from a configuration.
	get func(*Config) any
	// set writes the option in a configuration, or says why the value isn't
	// accepted and leaves it alone. r is the range that applies, for a number.
	set func(c *Config, raw json.RawMessage, r Range) *message.Message
	// numbers is the accepted range; zero for what isn't a number.
	numbers Range
}

// settings are the options the screen changes, in the order the first problem
// is looked for. The others stay only in dwnvr.yaml: what connects dwnvr to the
// other containers, what depends on each camera, and what is there for
// protection.
var settings = []setting{
	{
		name: "language",
		get:  func(c *Config) any { return c.Language },
		set: func(c *Config, raw json.RawMessage, _ Range) *message.Message {
			v, m := decode[string]("language", raw)
			if m != nil {
				return m
			}
			if language.OrEmpty(v) == "" {
				return unknownValue("language", v, language.Known)
			}
			c.Language = v
			return nil
		},
	},
	{
		name: "server.publicUrl",
		get:  func(c *Config) any { return c.Server.PublicURL },
		set: func(c *Config, raw json.RawMessage, _ Range) *message.Message {
			v, m := decode[string]("server.publicUrl", raw)
			if m != nil {
				return m
			}
			e, ok := checkPublicURL(v)
			if !ok {
				return msgPublicURLInvalid.With(message.Params{"value": v})
			}
			c.Server.PublicURL = e
			return nil
		},
	},
	{
		name:    "storage.minFreeMB",
		get:     func(c *Config) any { return c.Storage.MinFreeMB },
		set:     number("storage.minFreeMB", func(c *Config) *int64 { return &c.Storage.MinFreeMB }),
		numbers: MinFreeMBRange,
	},
	{
		name:    "defaults.maxDays",
		get:     func(c *Config) any { return c.Defaults.MaxDays },
		set:     number("defaults.maxDays", func(c *Config) *int { return &c.Defaults.MaxDays }),
		numbers: MaxDaysRange,
	},
	{
		name: "defaults.detect",
		get:  func(c *Config) any { return c.Defaults.Detect },
		set: func(c *Config, raw json.RawMessage, _ Range) *message.Message {
			v, m := decode[bool]("defaults.detect", raw)
			if m == nil {
				c.Defaults.Detect = v
			}
			return m
		},
	},
	{
		name:    "defaults.detectSensitivity",
		get:     func(c *Config) any { return c.Defaults.DetectSensitivity },
		set:     number("defaults.detectSensitivity", func(c *Config) *int { return &c.Defaults.DetectSensitivity }),
		numbers: sensitivityRange,
	},
	{
		name: "alerts.email.to",
		// Never nil: an empty list goes out as [], and compares equal to another.
		get: func(c *Config) any { return append([]string{}, c.Alerts.Email.To...) },
		set: func(c *Config, raw json.RawMessage, _ Range) *message.Message {
			to, m := decode[[]string]("alerts.email.to", raw)
			if m != nil {
				return m
			}
			for i, p := range to {
				to[i] = strings.TrimSpace(p)
				if !bareAddress(to[i]) {
					return msgAddressInvalid.With(message.Params{"value": to[i]})
				}
			}
			// The warnings of the list in dwnvr.yaml go away with it.
			c.Alerts.Email = AlertsEmail{To: to}
			c.Alerts.Email.Warnings = c.Alerts.Email.check(c.SMTP)
			return nil
		},
	},
}

// decode reads the JSON of an option. A null isn't a value: in the API it means
// "go back to dwnvr.yaml", and it never gets here.
func decode[T any](name string, raw json.RawMessage) (T, *message.Message) {
	var v *T
	if err := json.Unmarshal(raw, &v); err != nil || v == nil {
		var zero T
		return zero, msgSettingUnreadable.With(message.Params{"field": name})
	}
	return *v, nil
}

// number is the set of an option that is a number with a range.
func number[T int | int64](name string, at func(*Config) *T) func(*Config, json.RawMessage, Range) *message.Message {
	return func(c *Config, raw json.RawMessage, r Range) *message.Message {
		v, m := decode[T](name, raw)
		if m != nil {
			return m
		}
		if !r.Contains(int64(v)) {
			return r.reject(name, v)
		}
		*at(c) = v
		return nil
	}
}

// readSettings reads every option the screen changes from a configuration.
func readSettings(c *Config) map[string]any {
	values := make(map[string]any, len(settings))
	for _, s := range settings {
		values[s.name] = s.get(c)
	}
	return values
}

// writtenIn says which options of the screen dwnvr.yaml writes, looking only at
// whether the key is there. It's what tells "from the file" from "dwnvr's
// default" when the two values are the same.
func writtenIn(b []byte) map[string]bool {
	written := map[string]bool{}
	var doc map[string]any
	if yaml.Unmarshal(b, &doc) != nil {
		return written
	}
	for _, s := range settings {
		var at any = doc
		for key := range strings.SplitSeq(s.name, ".") {
			section, _ := at.(map[string]any)
			at = section[key]
		}
		if at != nil {
			written[s.name] = true
		}
	}
	return written
}

// dropReplaced takes out of written the options whose value in dwnvr.yaml was
// refused, and that run with the code's default. before are the values as they
// were read, prior to the check.
func (c *Config) dropReplaced(before map[string]any) {
	p := defaults()
	for _, s := range settings {
		now := s.get(c)
		if !reflect.DeepEqual(now, before[s.name]) && reflect.DeepEqual(now, s.get(&p)) {
			delete(c.written, s.name)
		}
	}
}

// SettingsPath is where the Settings screen writes, next to cameras.json.
// dwnvr.yaml is never rewritten: that would erase the comments of whoever wrote
// it.
func (c *Config) SettingsPath() string { return filepath.Join(c.dir, "settings.json") }

// Live is the configuration in effect, which the Settings screen changes with
// dwnvr running: dwnvr.yaml, with the values of settings.json on top.
//
// Get returns a whole configuration that never changes; saving swaps it for
// another. So whoever reads it takes no lock, and never waits for the write to
// disk. Whoever needs the current value asks for it again, instead of keeping
// what Get returned.
type Live struct {
	// file is dwnvr.yaml with the code's defaults: what applies when the screen
	// chose nothing.
	file  *Config
	state atomic.Pointer[liveState]
	// unreadable is why settings.json couldn't be read at boot. Only OpenLive
	// writes it.
	unreadable error
}

// liveState is the configuration in effect and the choices it came from,
// swapped together.
type liveState struct {
	cfg *Config
	// chosen is what settings.json has: the value of each option the screen
	// changed. A name this version doesn't know stays, for the version that
	// wrote it.
	chosen map[string]json.RawMessage
}

// NewLive is the configuration without settings.json.
func NewLive(file *Config) *Live {
	l := &Live{file: file}
	l.state.Store(&liveState{cfg: file})
	return l
}

// OpenLive puts settings.json on top of dwnvr.yaml. The file doesn't exist until
// the first change on the screen.
//
// None of its problems stops dwnvr from recording. A value that isn't accepted
// gives way to the one in dwnvr.yaml, with a Warning. With the file unreadable,
// dwnvr.yaml applies whole and the error comes back; the Live returned works,
// and refuses to save, so as not to write over what might be fixed by hand.
func OpenLive(file *Config) (*Live, []Warning, error) {
	l := NewLive(file)
	b, err := os.ReadFile(file.SettingsPath())
	if errors.Is(err, fs.ErrNotExist) {
		return l, nil, nil
	}
	chosen := map[string]json.RawMessage{}
	if err == nil {
		err = json.Unmarshal(b, &chosen)
	}
	if err != nil {
		l.unreadable = fmt.Errorf("%s: %w", file.SettingsPath(), err)
		return l, nil, l.unreadable
	}

	cfg := *file
	var warnings []Warning
	for _, s := range settings {
		raw, ok := chosen[s.name]
		if !ok {
			continue
		}
		if m := s.set(&cfg, raw, s.numbers); m != nil {
			warnings = append(warnings, Warning{Problem: m, InEffect: s.get(file)})
			delete(chosen, s.name)
		}
	}
	l.state.Store(&liveState{cfg: &cfg, chosen: chosen})
	return l, warnings, nil
}

// Get returns the configuration in effect. It's shared: whoever gets it doesn't
// change it.
func (l *Live) Get() *Config { return l.state.Load().cfg }

// Unreadable says why settings.json couldn't be read at boot, or nil.
func (l *Live) Unreadable() error { return l.unreadable }

// SettingSource is where the value of an option comes from.
type SettingSource string

const (
	// FromScreen is a value chosen on the Settings screen (settings.json).
	FromScreen SettingSource = "screen"
	// FromFile is a value written in dwnvr.yaml.
	FromFile SettingSource = "file"
	// FromDefault is dwnvr's own default.
	FromDefault SettingSource = "default"
)

// SettingValue is a value and where it comes from.
type SettingValue struct {
	Value  any           `json:"value"`
	Source SettingSource `json:"source"`
}

// SettingInfo is an option as the screen shows it.
type SettingInfo struct {
	SettingValue
	// Fallback is what applies if the choice made on the screen is dropped. Only
	// there with Source FromScreen.
	Fallback *SettingValue `json:"fallback,omitempty"`
	// Range is the accepted range of a number.
	Range *Range `json:"range,omitempty"`
}

// Settings returns the options the screen changes, by name. limits replaces the
// range of the ones in it (see MinFreeMBRangeOn).
func (l *Live) Settings(limits map[string]Range) map[string]SettingInfo {
	st := l.state.Load()
	infos := make(map[string]SettingInfo, len(settings))
	for _, s := range settings {
		file := SettingValue{Value: s.get(l.file), Source: FromDefault}
		if l.file.written[s.name] {
			file.Source = FromFile
		}
		info := SettingInfo{SettingValue: file}
		if _, ok := st.chosen[s.name]; ok {
			info = SettingInfo{Value: s.get(st.cfg), Source: FromScreen, Fallback: &file}
		}
		if r := s.rangeWith(limits); r != (Range{}) {
			info.Range = &r
		}
		infos[s.name] = info
	}
	return infos
}

func (s setting) rangeWith(limits map[string]Range) Range {
	if r, ok := limits[s.name]; ok {
		return r
	}
	return s.numbers
}

// SettingsChange is a change already checked and not saved yet: it's what lets
// the API look at what the new configuration would do before it applies.
type SettingsChange struct {
	// Config is the configuration as it would be.
	Config *Config
	// Changed are the options whose value in effect changes. One that was
	// chosen with the value it already had isn't here, though it is saved.
	Changed []string

	chosen map[string]json.RawMessage
}

// Touches says whether any of the options changes.
func (ch *SettingsChange) Touches(names ...string) bool {
	return slices.ContainsFunc(names, func(n string) bool { return slices.Contains(ch.Changed, n) })
}

// Change checks new values, by the option's name, over the configuration in
// effect; a JSON null drops the screen's choice and goes back to dwnvr.yaml.
// Nothing applies until Save. limits is the one of Settings.
func (l *Live) Change(values map[string]json.RawMessage, limits map[string]Range) (*SettingsChange, *message.Message) {
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if !slices.ContainsFunc(settings, func(s setting) bool { return s.name == name }) {
			return nil, msgSettingUnknown.With(message.Params{"field": name})
		}
	}

	st := l.state.Load()
	next := *l.file
	ch := &SettingsChange{Config: &next, chosen: maps.Clone(st.chosen)}
	if ch.chosen == nil {
		ch.chosen = map[string]json.RawMessage{}
	}
	for _, s := range settings {
		r := s.numbers // what was already saved isn't checked against the limits again
		if raw, ok := values[s.name]; ok {
			if string(raw) == "null" {
				delete(ch.chosen, s.name)
			} else {
				ch.chosen[s.name] = raw
				r = s.rangeWith(limits)
			}
		}
		if raw, ok := ch.chosen[s.name]; ok {
			if m := s.set(&next, raw, r); m != nil {
				return nil, m
			}
			// The value as it was understood, without the spaces around an address
			// or the slash at the end of a URL.
			if clean, err := json.Marshal(s.get(&next)); err == nil {
				ch.chosen[s.name] = clean
			}
		}
		if !reflect.DeepEqual(s.get(st.cfg), s.get(&next)) {
			ch.Changed = append(ch.Changed, s.name)
		}
	}
	return ch, nil
}

// Save writes the change to settings.json and puts it in effect. The disk comes
// first: a value that applied and wasn't written would be undone by the next
// restart, with nobody noticing.
//
// The change was made over the configuration of that moment. Whoever changes
// from more than one goroutine queues from Change to Save; the API does that
// with Server.registry.
func (l *Live) Save(ch *SettingsChange) error {
	if l.unreadable != nil {
		return l.unreadable
	}
	b, err := json.MarshalIndent(ch.chosen, "", "  ")
	if err != nil {
		return err
	}
	if err := WriteAtomic(l.file.SettingsPath(), append(b, '\n'), 0o600); err != nil {
		return err
	}
	l.state.Store(&liveState{cfg: ch.Config, chosen: ch.chosen})
	return nil
}
