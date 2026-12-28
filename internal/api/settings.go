package api

import (
	"encoding/json"
	"net/http"

	"github.com/mhagnumdw/dwnvr/internal/config"
	"github.com/mhagnumdw/dwnvr/internal/message"
	"github.com/mhagnumdw/dwnvr/internal/retention"
)

// settingsInfo is what the Settings screen shows.
type settingsInfo struct {
	// Settings are the options, by the name they have in dwnvr.yaml.
	Settings map[string]config.SettingInfo `json:"settings"`
	// OwnDetection are the cameras with their own value for the detection
	// defaults, by the option's name: they don't follow what changes here.
	OwnDetection map[string][]string `json:"ownDetection"`
	Disk         *settingsDisk       `json:"disk,omitempty"`
	// SMTP says whether the e-mail is on: without it, the e-mail options do
	// nothing.
	SMTP bool `json:"smtp"`
	// Problem is settings.json being unreadable: nothing saves until it is fixed.
	Problem *message.Message `json:"problem,omitempty"`
}

type settingsDisk struct {
	FreeBytes  int64 `json:"freeBytes"`
	TotalBytes int64 `json:"totalBytes"`
}

// handleSettings lists the options the screen changes, each one with where its
// value comes from.
func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.settingsInfo())
}

func (s *Server) settingsInfo() settingsInfo {
	info := settingsInfo{
		Settings:     s.live.Settings(s.settingLimits()),
		OwnDetection: map[string][]string{},
		SMTP:         s.cfg().SMTP.Enabled(),
	}
	for _, c := range s.mgr.Cameras() {
		name := s.cfg().Resolve(c).Name
		if c.Detect != nil {
			info.OwnDetection["defaults.detect"] = append(info.OwnDetection["defaults.detect"], name)
		}
		if c.DetectSensitivity != 0 {
			info.OwnDetection["defaults.detectSensitivity"] =
				append(info.OwnDetection["defaults.detectSensitivity"], name)
		}
	}
	root := s.cfg().Storage.Root
	free, errFree := retention.FreeBytes(root)
	total, errTotal := retention.TotalBytes(root)
	if errFree == nil && errTotal == nil {
		info.Disk = &settingsDisk{FreeBytes: free, TotalBytes: total}
	}
	if s.live.Unreadable() != nil {
		info.Problem = msgSettingsUnreadable.New()
	}
	return info
}

// settingLimits are the ranges that depend on this machine. With the disk
// unreadable there's no cap, and the confirmation still stands.
func (s *Server) settingLimits() map[string]config.Range {
	total, err := retention.TotalBytes(s.cfg().Storage.Root)
	if err != nil {
		return nil
	}
	return map[string]config.Range{"storage.minFreeMB": config.MinFreeMBRangeOn(total)}
}

// settingsLoss is the refusal of a change that deletes recordings, with what
// would go away. The screen shows it and sends the change again, confirmed.
type settingsLoss struct {
	*message.Message
	Loss []retention.CameraLoss `json:"loss"`
}

// handleSaveSettings saves the options that came, all or none, and puts them in
// effect without restarting. A null goes back to the value of dwnvr.yaml.
//
// The confirmation is asked here, and not only on the screen: the deletion has
// no way back, and whoever calls the API directly deserves the same question.
func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Changes       map[string]json.RawMessage `json:"changes"`
		ConfirmDelete bool                       `json:"confirmDelete"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, msgInvalidBody.New())
		return
	}
	if s.live.Unreadable() != nil {
		writeError(w, http.StatusConflict, msgSettingsUnreadable.New())
		return
	}

	// The same queue as the cameras: saving one compares it with the defaults
	// (see DropNewDefaults), and the detection is reapplied through the Manager.
	s.registry.Lock()
	defer s.registry.Unlock()

	ch, m := s.live.Change(req.Changes, s.settingLimits())
	if m != nil {
		writeError(w, http.StatusBadRequest, m)
		return
	}

	if ch.Touches("defaults.maxDays", "storage.minFreeMB") {
		loss, err := s.ret.Loss(ch.Config)
		if err != nil {
			s.fail(w, msgCountingLoss, err)
			return
		}
		if len(loss) > 0 && !req.ConfirmDelete {
			if sw, ok := w.(*statusWriter); ok {
				sw.asking = true
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(settingsLoss{msgSettingsDelete.New(), loss})
			return
		}
		for _, l := range loss {
			s.log.Warn("the new settings delete recordings on the next pass",
				"cam", l.ID, "days", l.Days, "mb", l.Bytes>>20)
		}
	}

	before := s.cfg()
	if err := s.live.Save(ch); err != nil {
		s.fail(w, msgSavingSettings, err)
		return
	}
	if ch.Touches("defaults.detect", "defaults.detectSensitivity") {
		s.mgr.ReapplyDetection(before)
	}
	if ch.Touches("alerts.email.to", "server.publicUrl", "language") {
		s.mgr.ReloadNotifiers(ch.Touches("alerts.email.to"))
	}
	s.log.Info("settings saved", "changed", ch.Changed)
	writeJSON(w, s.settingsInfo())
}
