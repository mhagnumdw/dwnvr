package retention

import (
	"slices"
	"time"

	"github.com/mhagnumdw/dwnvr/internal/config"
)

// CameraLoss is what a camera would lose: whole days, the oldest ones.
type CameraLoss struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Days  int    `json:"days"`
	Bytes int64  `json:"bytes"`
}

// cameraDay is a day of recordings of a camera.
type cameraDay struct{ cam, day string }

// snapshot is the storage at one instant. The two configurations are compared
// over the same one: read twice, what changed on the disk in between would look
// like an effect of the configuration.
type snapshot struct {
	now  time.Time
	free int64
	// days are those of each camera, by id, the oldest first.
	days map[string][]daySize
}

type daySize struct {
	cameraDay
	bytes int64
}

// Loss says which recordings the next pass would delete with the configuration
// next, and wouldn't with the one in effect. Empty when changing deletes
// nothing. It's the question the Settings screen asks before saving, because
// there's no way back.
//
// It only looks at the two limits that screen changes, the maximum age and the
// minimum free disk. The quota is the same in both configurations.
func (m *Manager) Loss(next *config.Config) ([]CameraLoss, error) {
	current := m.live.Get()
	s := snapshot{now: m.now(), days: map[string][]daySize{}}
	if max(current.Storage.MinFreeMB, next.Storage.MinFreeMB) > 0 {
		var err error
		if s.free, err = m.free(m.store.Root()); err != nil {
			return nil, err
		}
	}
	for _, c := range m.cameras() {
		idx := m.store.Camera(c.ID)
		for _, d := range idx.Days() {
			s.days[c.ID] = append(s.days[c.ID],
				daySize{cameraDay{c.ID, d.Day}, d.Bytes + idx.FramesBytes(d.Day)})
		}
	}
	now, then := m.doomed(current, s), m.doomed(next, s)

	var losses []CameraLoss
	for _, c := range m.resolved(next) {
		l := CameraLoss{ID: c.ID, Name: c.Name}
		for d, bytes := range then {
			if _, already := now[d]; d.cam == c.ID && !already {
				l.Days++
				l.Bytes += bytes
			}
		}
		if l.Days > 0 {
			losses = append(losses, l)
		}
	}
	return losses, nil
}

// doomed is the days that a pass with cfg would delete, with the size of each
// one. It follows enforceMaxDays and enforceFreeSpace without touching the disk
// (TestLossIsWhatThePassDeletes compares the two).
func (m *Manager) doomed(cfg *config.Config, s snapshot) map[cameraDay]int64 {
	gone := map[cameraDay]int64{}
	free := s.free
	var kept []daySize
	for _, cam := range m.resolved(cfg) {
		for _, d := range s.days[cam.ID] {
			if cam.MaxDays > 0 && d.day < cutoff(s.now, cam.MaxDays) {
				gone[d.cameraDay] = d.bytes
				free += d.bytes
				continue
			}
			kept = append(kept, d)
		}
	}

	minFree := cfg.Storage.MinFreeMB << 20
	if minFree <= 0 {
		return gone
	}

	// The oldest day of any camera first. The sort is stable, so on the same day
	// the cameras go in the order of the list, like oldestDay.
	slices.SortStableFunc(kept, func(a, b daySize) int {
		switch {
		case a.day < b.day:
			return -1
		case a.day > b.day:
			return 1
		}
		return 0
	})
	for _, d := range kept {
		// A day with nothing to free ends the pass, as in enforceFreeSpace.
		if free >= minFree {
			break
		}
		gone[d.cameraDay] = d.bytes
		free += d.bytes
		if d.bytes == 0 {
			break
		}
	}
	return gone
}
