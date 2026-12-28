package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mhagnumdw/dwnvr/internal/config"
	"github.com/mhagnumdw/dwnvr/internal/recorder"
	"github.com/mhagnumdw/dwnvr/internal/retention"
	"github.com/mhagnumdw/dwnvr/internal/store"
)

func postSettings(t *testing.T, s *Server, body string) (int, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	s.handleSaveSettings(w, httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body)))
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%s: %v", w.Body, err)
	}
	return w.Code, resp
}

func withRetention(s *Server) {
	s.ret = retention.New(s.live, s.store, s.mgr.Cameras, s.log)
}

// TestSettingsThatDeleteAskFirst: a change that deletes recordings is refused
// with what would go away, changes nothing, and goes through confirmed.
func TestSettingsThatDeleteAskFirst(t *testing.T) {
	s, cam := testServer(t)
	withRetention(s)
	for _, days := range []int{20, 15, 0} {
		at := time.Now().AddDate(0, 0, -days)
		if err := cam.Append(store.Entry{StartMs: at.UnixMilli(), DurMs: 60_000, Size: 1000}); err != nil {
			t.Fatal(err)
		}
	}

	code, resp := postSettings(t, s, `{"changes": {"defaults.maxDays": 10}}`)
	loss, _ := resp["loss"].([]any)
	if code != http.StatusConflict || resp["code"] != "settingsDeleteRecordings" || len(loss) != 1 {
		t.Fatalf("%d %v, want 409 with the loss of one camera", code, resp)
	}
	if l := loss[0].(map[string]any); l["name"] != "Teste" || l["days"] != 2.0 || l["bytes"] != 2000.0 {
		t.Errorf("loss %v, want 2 days and 2000 bytes of Teste", l)
	}
	if _, err := os.Stat(s.cfg().SettingsPath()); !os.IsNotExist(err) || s.cfg().Defaults.MaxDays != 0 {
		t.Error("the refused change was saved")
	}

	if code, resp := postSettings(t, s, `{"changes": {"defaults.maxDays": 10}, "confirmDelete": true}`); code != http.StatusOK {
		t.Fatalf("confirmed: %d %v", code, resp)
	}
	if s.cfg().Defaults.MaxDays != 10 {
		t.Error("the confirmed change isn't in effect")
	}
	// Loosening deletes nothing, and asks nothing.
	if code, resp := postSettings(t, s, `{"changes": {"defaults.maxDays": null}}`); code != http.StatusOK {
		t.Errorf("back to the file: %d %v", code, resp)
	}
}

// TestSettingsReachTheCameras: the detection default reaches the camera that
// inherits it with the recording going on, and not the one with its own value.
func TestSettingsReachTheCameras(t *testing.T) {
	s, _ := testServer(t)
	open := withGo2RTC(t, s)
	withRetention(s)
	no := false
	s.mgr.Set(config.Camera{ID: "cam_a", Name: "Própria", Enabled: true, Detect: &no})
	waitOpen(t, open, 2)
	connectedAt := map[string]time.Time{}
	for _, c := range s.mgr.Status() {
		connectedAt[c.ID] = c.ConnectedAt
	}

	code, resp := postSettings(t, s, `{"changes": {"defaults.detect": true}}`)
	if code != http.StatusOK {
		t.Fatalf("%d %v", code, resp)
	}
	own, _ := json.Marshal(resp["ownDetection"])
	if string(own) != `{"defaults.detect":["Própria"]}` {
		t.Errorf("ownDetection %s", own)
	}
	if n := open.Load(); n != 2 {
		t.Errorf("%d connections, want the same 2", n)
	}
	for _, c := range s.mgr.Status() {
		if !c.ConnectedAt.Equal(connectedAt[c.ID]) {
			t.Errorf("%s reconnected", c.ID)
		}
		if inherits := c.ID == "cam_test"; c.Detect != inherits {
			t.Errorf("%s: detect %v, want %v", c.ID, c.Detect, inherits)
		}
	}
}

// TestUnreadableSettingsRefuseToSave: the screen shows the problem, and saving
// doesn't write over the file.
func TestUnreadableSettingsRefuseToSave(t *testing.T) {
	s, _ := testServer(t)
	if err := os.WriteFile(s.cfg().SettingsPath(), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.live, _, _ = config.OpenLive(s.cfg())
	s.mgr = recorder.NewManager(s.live, nil, s.store, s.log)

	if p := s.settingsInfo().Problem; p == nil || p.Code != "settingsUnreadable" {
		t.Errorf("problem %+v", p)
	}
	if code, resp := postSettings(t, s, `{"changes": {"language": "en-US"}}`); code != http.StatusConflict {
		t.Errorf("%d %v, want 409", code, resp)
	}
}
