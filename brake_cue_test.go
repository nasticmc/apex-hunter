package main

import "testing"

func TestBrakeTiming(t *testing.T) {
	for _, tc := range []struct {
		d    float64
		want string
	}{{94, "6 m EARLY"}, {96, "ON MARK"}, {106, "6 m LATE"}, {166, ""}} {
		c := Coach{ref: Lap{{D: 100}}, cur: Lap{{D: tc.d - 1}, {D: tc.d, B: .15}}}
		c.Zones = []Zone{{Start: 30, Mark: 100, End: 190}}
		c.Sample = c.cur[1]
		c.brakeCue()
		if c.Brake.Text != tc.want {
			t.Errorf("at %v got %v", tc.d, c.Brake)
		}
		c.T = 3
		c.D += 3
		c.cur = append(c.cur, Sample{D: c.D - 1}, c.Sample)
		c.brakeCue()
		if c.Brake.Zone != 0 {
			t.Fatal("second press renewed expired cue")
		}
	}
}
func TestHUDPriority(t *testing.T) {
	s := State{Status: "Recording", Brake: BrakeCue{Zone: 1}, Race: RaceInfo{Spotter: "Car left."}}
	if h := hudSnapshot(s, 0, "", ""); !h.Spotter || h.Brake.Zone != 1 || h.Message != "Car left." {
		t.Fatal(h)
	}
	if h := hudSnapshot(s, 500, "", ""); h.Spotter || h.Brake.Zone != 0 {
		t.Fatal(h)
	}
}
