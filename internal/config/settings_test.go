package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// openWith writes the two files, the ones that aren't empty, and opens them as
// main does.
func openWith(t *testing.T, yamlText, settingsText string) (*Live, []Warning, error) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"dwnvr.yaml": yamlText, "settings.json": settingsText} {
		if text == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg, _, err := Load(filepath.Join(dir, "dwnvr.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return OpenLive(cfg)
}

func changes(t *testing.T, text string) map[string]json.RawMessage {
	t.Helper()
	var v map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// save makes the change and saves it, and fails the test if it's refused.
func save(t *testing.T, l *Live, text string) *SettingsChange {
	t.Helper()
	ch, m := l.Change(changes(t, text), nil)
	if m != nil {
		t.Fatalf("%s refused: %v", text, m)
	}
	if err := l.Save(ch); err != nil {
		t.Fatal(err)
	}
	return ch
}

// TestSettingsPrecedence: the screen's value, then dwnvr.yaml, then the code's
// default, and each one says where it came from.
func TestSettingsPrecedence(t *testing.T) {
	l, warnings, err := openWith(t,
		"storage:\n  minFreeMB: 4096\ndefaults:\n  detectSensitivity: 5\n  maxDays: 10\n",
		`{"defaults.maxDays": 30}`)
	if err != nil || len(warnings) > 0 {
		t.Fatal(err, warnings)
	}
	got := l.Settings(nil)
	for name, want := range map[string]SettingInfo{
		"defaults.maxDays": {SettingValue: SettingValue{30, FromScreen},
			Fallback: &SettingValue{10, FromFile}, Range: &MaxDaysRange},
		"storage.minFreeMB": {SettingValue: SettingValue{int64(4096), FromFile}, Range: &MinFreeMBRange},
		// The same number as the default, but written: it comes from the file.
		"defaults.detectSensitivity": {SettingValue: SettingValue{5, FromFile}, Range: &sensitivityRange},
		"language":                   {SettingValue: SettingValue{"pt-BR", FromDefault}},
		"alerts.email.to":            {SettingValue: SettingValue{[]string{}, FromDefault}},
	} {
		if !reflect.DeepEqual(got[name], want) {
			t.Errorf("%s: %+v, want %+v", name, got[name], want)
		}
	}
	if d := l.Get().Defaults.MaxDays; d != 30 {
		t.Errorf("maxDays in effect %d, want 30", d)
	}
}

// TestRefusedFileValueIsTheDefault: a value of dwnvr.yaml that the boot swapped
// for the default doesn't show up as coming from the file.
func TestRefusedFileValueIsTheDefault(t *testing.T) {
	l, _, err := openWith(t, "language: xx\nstorage:\n  minFreeMB: -1\nserver:\n  publicUrl: https://a.example/\n", "")
	if err != nil {
		t.Fatal(err)
	}
	got := l.Settings(nil)
	for name, want := range map[string]SettingSource{
		"language": FromDefault, "storage.minFreeMB": FromDefault, "server.publicUrl": FromFile,
	} {
		if got[name].Source != want {
			t.Errorf("%s: source %s, want %s", name, got[name].Source, want)
		}
	}
}

// TestSaveSettings: only what was changed goes to the file, it survives a
// restart, and a null goes back to dwnvr.yaml.
func TestSaveSettings(t *testing.T) {
	l, _, err := openWith(t, "defaults:\n  maxDays: 10\n", "")
	if err != nil {
		t.Fatal(err)
	}
	path := l.Get().SettingsPath()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("settings.json created without a change")
	}
	before := l.Get()

	ch := save(t, l, `{"defaults.maxDays": 20, "alerts.email.to": [" a@example.com ", "A@example.com"],
		"server.publicUrl": "https://a.example/", "language": "pt-BR"}`)
	if want := []string{"server.publicUrl", "defaults.maxDays", "alerts.email.to"}; !reflect.DeepEqual(ch.Changed, want) {
		t.Errorf("changed %v, want %v: the language already was that one", ch.Changed, want)
	}
	if before.Defaults.MaxDays != 10 {
		t.Error("the configuration somebody already had changed")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("settings.json with mode %o, want 600", info.Mode().Perm())
	}
	b, _ := os.ReadFile(path)
	want := map[string]any{"defaults.maxDays": 20.0, "alerts.email.to": []any{"a@example.com"},
		"server.publicUrl": "https://a.example", "language": "pt-BR"}
	var saved map[string]any
	if err := json.Unmarshal(b, &saved); err != nil || !reflect.DeepEqual(saved, want) {
		t.Errorf("settings.json %s (%v), want %v", b, err, want)
	}

	file, _, err := Load(filepath.Join(filepath.Dir(path), "dwnvr.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	again, warnings, err := OpenLive(file)
	if err != nil || len(warnings) > 0 {
		t.Fatal(err, warnings)
	}
	if !reflect.DeepEqual(again.Settings(nil), l.Settings(nil)) {
		t.Errorf("after the restart %+v, want %+v", again.Settings(nil), l.Settings(nil))
	}

	save(t, l, `{"defaults.maxDays": null}`)
	if got := l.Settings(nil)["defaults.maxDays"]; got.Source != FromFile || got.Value != 10 {
		t.Errorf("maxDays %+v, want the 10 of the file", got)
	}
}

// TestSettingsRefused: none of the values applies when one of them isn't
// accepted, and the refusal says which.
func TestSettingsRefused(t *testing.T) {
	limits := map[string]Range{"storage.minFreeMB": MinFreeMBRangeOn(100 << 30)} // 25,600 MB
	for text, code := range map[string]string{
		`{"defaults.maxDays": 5, "server.listen": ":80"}`:   "settingUnknown",
		`{"defaults.maxDays": "5"}`:                         "settingUnreadable",
		`{"defaults.maxDays": 5, "defaults.detect": 1}`:     "settingUnreadable",
		`{"defaults.maxDays": -1}`:                          "valueTooLow",
		`{"storage.minFreeMB": 25601}`:                      "valueOutOfRangeUnit",
		`{"defaults.detectSensitivity": 9}`:                 "valueOutOfRange",
		`{"language": "xx"}`:                                "valueUnknown",
		`{"server.publicUrl": "dwnvr.example"}`:             "publicUrlInvalid",
		`{"alerts.email.to": ["Fulano <f@example.com>"]}`:   "addressInvalid",
		`{"alerts.email.to": ["f@example.com", "example"]}`: "addressInvalid",
	} {
		l, _, _ := openWith(t, "", "")
		if _, m := l.Change(changes(t, text), limits); m == nil || m.Code != code {
			t.Errorf("%s: %+v, want %s", text, m, code)
		}
		if d := l.Get().Defaults.MaxDays; d != 0 {
			t.Errorf("%s: applied anyway", text)
		}
	}
	l, _, _ := openWith(t, "", "")
	if _, m := l.Change(changes(t, `{"storage.minFreeMB": 25600}`), limits); m != nil {
		t.Errorf("the cap itself refused: %v", m)
	}
}

// TestBrokenSettingsFile: a bad value gives way to dwnvr.yaml with a warning,
// and an unreadable file leaves dwnvr.yaml whole and is never written over.
func TestBrokenSettingsFile(t *testing.T) {
	l, warnings, err := openWith(t, "defaults:\n  maxDays: 10\n",
		`{"defaults.maxDays": -5, "defaults.detect": true, "from.the.future": {"a": 1}}`)
	if err != nil || len(warnings) != 1 || warnings[0].InEffect != 10 {
		t.Fatalf("err %v, warnings %+v; want one, with 10 in effect", err, warnings)
	}
	if c := l.Get().Defaults; c.MaxDays != 10 || !c.Detect {
		t.Errorf("defaults %+v, want maxDays from the file and detect on", c)
	}
	// What this version doesn't know stays for the one that wrote it.
	save(t, l, `{"defaults.detect": false}`)
	if b, _ := os.ReadFile(l.Get().SettingsPath()); !strings.Contains(string(b), "from.the.future") {
		t.Errorf("the unknown option was lost: %s", b)
	}

	l, _, err = openWith(t, "defaults:\n  maxDays: 10\n", `{"defaults.maxDays": 5`)
	if err == nil || l.Unreadable() == nil || l.Get().Defaults.MaxDays != 10 {
		t.Fatalf("err %v, maxDays %d; want an error and the 10 of the file", err, l.Get().Defaults.MaxDays)
	}
	ch, m := l.Change(changes(t, `{"defaults.maxDays": 7}`), nil)
	if m != nil {
		t.Fatal(m)
	}
	if err := l.Save(ch); err == nil {
		t.Error("saved over an unreadable file")
	}
	if b, _ := os.ReadFile(l.Get().SettingsPath()); string(b) != `{"defaults.maxDays": 5` {
		t.Errorf("the unreadable file changed: %s", b)
	}
}

func TestMinFreeCapFitsTheDefault(t *testing.T) {
	if r := MinFreeMBRangeOn(1 << 30); !r.Contains(DefaultMinFreeMB) {
		t.Errorf("range %+v refuses the default on a small disk", r)
	}
}
