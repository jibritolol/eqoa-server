package entity

import "math"

// Only used by the land encounters in trialFloorStep. On a slope the
// player's Y can be several units inside the ground four units ahead.
// In Endurance the open terrain is a separate level above the hallway.
type trialPoint struct{ x, y, z float32 }

type trialFloor struct {
	ground Ground
	env    Env
	origin trialPoint
	world  uint8
	edge   float32
	others []trialPoint
}

// SpawnTrialOnFloor starts with the usual arc. Take a snapshot so probing
// walls, slopes and alternative positions never holds the world's lock.
func (w *World) SpawnTrialOnFloor(name string, p *Player, i, n int, others []EntityID) (EntityID, string, bool) {
	if p == nil {
		return 0, "", false
	}
	w.mu.RLock()
	t := w.npcByNameForLocked(name, p.World)
	if t == nil {
		w.mu.RUnlock()
		return 0, "", false
	}
	site := trialFloor{ground: w.ground, env: w.env, origin: trialPoint{p.X, p.Y, p.Z}, world: p.World, edge: questSpawnEdge(t)}
	for _, id := range others {
		if o := w.NPCs[id]; o != nil && o.QuestSpawn && !o.Dead && o.World == p.World {
			site.others = append(site.others, trialPoint{o.X, o.Y, o.Z})
		}
	}
	x, z := questSpawnXZ(p, site.edge, i, n)
	row := t.ServerID
	w.mu.RUnlock()

	at := site.choose(x, z)
	w.mu.Lock()
	defer w.mu.Unlock()
	if p.World != site.world || w.NPCs[row] != t {
		return 0, "", false
	}
	return w.spawnQuestCopyLocked(t, p, true, at.x, at.y, at.z)
}

// Support includes placed floors. The vertical window, foot clearance and
// horizontal search limits are local placement tolerances (work 3231).
// Never search from sky height, which would put a cave encounter upstairs.
func (s *trialFloor) fit(x, z float32) (trialPoint, bool) {
	const reach = 2.25
	var h float32
	var ok bool
	if g, has := s.ground.(supportGround); has {
		h, ok = g.Support(s.world, x, s.origin.y, z, reach, reach)
	} else {
		h, ok = s.ground.Floor(s.world, x, s.origin.y, z)
	}
	if !ok || h-s.origin.y > reach || s.origin.y-h > reach {
		return trialPoint{}, false
	}
	if g, has := s.ground.(Stands); has {
		y, _, roof, stand := g.Stand(s.world, x, h, z)
		if !stand || roof || y-h > 0.1 || h-y > 0.1 {
			return trialPoint{}, false
		}
	}
	if s.env != nil {
		if flags, known := s.env.Flags(s.world, x, h+0.6, z); known && flags&(envWater|envSlime|envMud|envLava) != 0 {
			return trialPoint{}, false
		}
	}
	p := s.origin
	if g, has := s.ground.(Sight); has {
		for _, dy := range [...]float32{0.75, 1.3} {
			if !g.Sees(s.world, p.x, p.y+dy, p.z, x, h+dy, z) {
				return trialPoint{}, false
			}
		}
	}
	if g, has := s.ground.(Walls); has && g.Wall(s.world, p.x, p.y+0.8, p.z, x, h+0.8, z) {
		return trialPoint{}, false
	}
	return trialPoint{x, h, z}, true
}

func (s *trialFloor) choose(x, z float32) trialPoint {
	if s.ground == nil {
		return trialPoint{x, s.origin.y, z}
	}
	// Prefer a separated point. If space is tight, keep the clearest
	// supported spot available so the last copy cannot block progress.
	best := s.origin
	var bestRoom float32
	const rays = 48
	minPlayer := max(float32(2.8), s.edge+humanRadius)
	minOther := max(float32(3.5), 2*s.edge)
	for ring := 0; ring <= 32; ring++ {
		for j := 0; j < rays; j++ {
			if ring == 0 && j != 0 {
				break
			}
			a := float64(j) * 2 * math.Pi / rays
			r := float32(ring) * 0.5
			sx, sz := x+r*float32(math.Sin(a)), z+r*float32(math.Cos(a))
			room := distXZ(sx, sz, s.origin.x, s.origin.z) / minPlayer
			for _, o := range s.others {
				room = min(room, distXZ(sx, sz, o.x, o.z)/minOther)
			}
			if room <= bestRoom {
				continue
			}
			v, ok := s.fit(sx, sz)
			if !ok {
				continue
			}
			if room >= 1 {
				return v
			}
			best, bestRoom = v, room
		}
	}
	return best
}
