package retention

import (
	"testing"

	"github.com/mhagnumdw/dwnvr/internal/config"
)

// TestLossIsWhatThePassDeletes compares the forecast with the pass itself, for
// each limit and for the two together. The free disk follows what is deleted.
func TestLossIsWhatThePassDeletes(t *testing.T) {
	cases := map[string]struct {
		maxDays   int
		minFreeMB int64
		want      map[string]int // days per camera
	}{
		"nothing":          {0, 10, map[string]int{}},
		"maximum age":      {2, 10, map[string]int{"cam_a": 2, "cam_b": 1}},
		"minimum free":     {0, 103, map[string]int{"cam_a": 2, "cam_b": 1}},
		"the two together": {3, 103, map[string]int{"cam_a": 2, "cam_b": 1}},
		"more than all":    {0, 100_000, map[string]int{"cam_a": 4, "cam_b": 3}},
		"own maximum age":  {1, 10, map[string]int{"cam_a": 2}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			cams := []config.Camera{{ID: "cam_a", Name: "A", QuotaMB: 1000}, {ID: "cam_b", QuotaMB: 1000}}
			if name == "own maximum age" {
				cams[1].MaxDays = 5 // it doesn't follow the default
			}
			m, st := newManager(t, 10, &cams)
			for _, d := range []int{4, 3, 1, 0} {
				record(t, st, "cam_a", daysAgo(d), 1, mb)
			}
			for _, d := range []int{3, 1, 0} {
				record(t, st, "cam_b", daysAgo(d), 1, mb)
			}
			total := func() int64 { return st.Camera("cam_a").TotalBytes() + st.Camera("cam_b").TotalBytes() }
			start := total()
			m.free = func(string) (int64, error) { return 100*mb + start - total(), nil }

			next := &config.Config{Storage: config.Storage{MinFreeMB: c.minFreeMB},
				Defaults: config.Defaults{MaxDays: c.maxDays}}
			loss, err := m.Loss(next)
			if err != nil {
				t.Fatal(err)
			}
			if total() != start {
				t.Fatal("asking deleted something")
			}
			got, bytes := map[string]int{}, int64(0)
			for _, l := range loss {
				got[l.ID] = l.Days
				bytes += l.Bytes
			}

			daysBefore := map[string]int{"cam_a": 4, "cam_b": 3}
			m.live = config.NewLive(next)
			if err := m.Enforce(); err != nil {
				t.Fatal(err)
			}
			for id, n := range daysBefore {
				deleted := n - len(st.Camera(id).Days())
				if got[id] != c.want[id] || deleted != c.want[id] {
					t.Errorf("%s: forecast %d days, the pass deleted %d, want %d", id, got[id], deleted, c.want[id])
				}
			}
			if freed := start - total(); freed != bytes {
				t.Errorf("forecast %d bytes, the pass freed %d", bytes, freed)
			}
			// With the new configuration in effect, choosing it again deletes nothing.
			if again, err := m.Loss(next); err != nil || len(again) > 0 {
				t.Errorf("the same configuration deletes %+v (%v)", again, err)
			}
		})
	}
}

// TestLossLeavesOutWhatWasAlreadyGoing: what the configuration in effect is
// about to delete isn't the change's doing.
func TestLossLeavesOutWhatWasAlreadyGoing(t *testing.T) {
	cams := []config.Camera{{ID: "cam_a", QuotaMB: 1000}}
	m, st := newManager(t, 0, &cams)
	for _, d := range []int{5, 3, 0} {
		record(t, st, "cam_a", daysAgo(d), 1, mb)
	}
	m.live = config.NewLive(&config.Config{Defaults: config.Defaults{MaxDays: 4}})
	loss, err := m.Loss(&config.Config{Defaults: config.Defaults{MaxDays: 2}})
	if err != nil || len(loss) != 1 || loss[0].Days != 1 || loss[0].Bytes != mb {
		t.Errorf("loss %+v (%v), want only the day of 3 days ago", loss, err)
	}
}

// TestLossCountsTheQuota: today the quota of cam_b frees the space that spares
// cam_a. The new maximum age deletes cam_a, and that is the change's doing.
func TestLossCountsTheQuota(t *testing.T) {
	cams := []config.Camera{{ID: "cam_a", QuotaMB: 1000}, {ID: "cam_b", QuotaMB: 2}}
	m, st := newManager(t, 100, &cams)
	record(t, st, "cam_a", daysAgo(5), 1, mb)
	record(t, st, "cam_b", daysAgo(0), 3, mb)
	total := func() int64 { return st.Camera("cam_a").TotalBytes() + st.Camera("cam_b").TotalBytes() }
	start := total()
	m.free = func(string) (int64, error) { return 99*mb + start - total(), nil }

	next := &config.Config{Storage: config.Storage{MinFreeMB: 100}, Defaults: config.Defaults{MaxDays: 2}}
	loss, err := m.Loss(next)
	if err != nil || len(loss) != 1 || loss[0].ID != "cam_a" || loss[0].Days != 1 {
		t.Errorf("loss %+v (%v), want the day of cam_a", loss, err)
	}
	if total() != start {
		t.Error("asking deleted something")
	}
	if err := m.Enforce(); err != nil {
		t.Fatal(err)
	}
	if n := len(st.Camera("cam_a").Days()); n != 1 {
		t.Errorf("the pass of today left %d days of cam_a, want 1", n)
	}
}
