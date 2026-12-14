package entity

import (
	"math"
	"testing"
)

// A corridor on a slope with a second walkable floor above it. Staying
// under the upper floor alone is insufficient: don't put a body in a
// wall, a liquid, or behind a blind corner.
type trialCorridor struct{}

func (trialCorridor) Floor(_ uint8, x, y, z float32) (float32, bool) {
	if y >= 53 {
		return 54, true
	}
	return 37 + (z-100)*0.2, true
}
func (g trialCorridor) Support(w uint8, x, y, z, up, down float32) (float32, bool) {
	h, _ := g.Floor(w, x, y, z)
	return h, h >= y-down && h <= y+up
}
func (g trialCorridor) Stand(w uint8, x, y, z float32) (float32, bool, bool, bool) {
	h, _ := g.Floor(w, x, y, z)
	return h, false, x < 96, true
}
func (trialCorridor) Sees(_ uint8, _, _, _, x, _, _ float32) bool { return x <= 104 }
func (trialCorridor) Wall(_ uint8, _, _, _, _, _, z float32) bool { return z > 105 }
func (trialCorridor) Flags(_ uint8, _, _, z float32) (uint32, bool) {
	if z < 92 {
		return envWater, true
	}
	return 0, true
}

func TestTrialFloorCorridor(t *testing.T) {
	g := trialCorridor{}
	s := trialFloor{ground: g, env: g, origin: trialPoint{100, 37, 100}, edge: humanRadius}
	for _, v := range [][2]float32{{95, 100}, {106, 100}, {100, 106}, {100, 91}, {100, 112}} {
		if _, ok := s.fit(v[0], v[1]); ok {
			t.Fatalf("accepted obstructed or wet %+v", v)
		}
	}
	for i := 0; i < 6; i++ {
		x, z := questSpawnXZ(&Player{X: 100, Z: 100}, humanRadius, i, 6)
		got := s.choose(x, z)
		if _, ok := s.fit(got.x, got.z); !ok || got.y != 37+(got.z-100)*0.2 {
			t.Fatalf("slot %d: bad floor %+v", i, got)
		}
		if distXZ(got.x, got.z, 100, 100) < 2.79 {
			t.Fatalf("slot %d overlaps the player", i)
		}
		for _, p := range s.others {
			if distXZ(got.x, got.z, p.x, p.z) < 3.49 {
				t.Fatalf("slot %d overlaps %+v at %+v", i, p, got)
			}
		}
		s.others = append(s.others, got)
	}
}

func TestTrialFloorKeepsOrdinarySpawnsAndHostility(t *testing.T) {
	w := NewWorld()
	p := &Player{ServerID: 901, X: 100, Y: 37, Z: 100, HP: 500, MaxHP: 500}
	w.Players[p.ServerID] = p
	w.NPCs[902] = &NPC{ServerID: 902, Name: "bear", HP: 50, MaxHP: 50}
	if _, _, ok := w.SpawnTrialOnFloor("missing", p, 0, 1, nil); ok {
		t.Fatal("copied a missing NPC")
	}
	check := func(id EntityID, y float32) {
		t.Helper()
		n := w.NPCs[id]
		if n == nil || !n.QuestSpawn || n.CurrentEnemy != p.ServerID || n.Y != n.SpawnY || math.Abs(float64(n.Y-y)) > .01 {
			t.Fatalf("copy %d wanted Y %g and hostile", id, y)
		}
	}
	id, _, _ := w.SpawnTrialOnFloor("bear", p, 0, 1, nil)
	check(id, 37) // no collision files
	w.SetGround(trialCorridor{})
	id, _, _ = w.SpawnTrialOnFloor("bear", p, 0, 1, nil)
	check(id, 37.8)
	id, _, _ = w.SpawnForQuestOf("bear", p, true, 0, 1)
	check(id, 37)
}
