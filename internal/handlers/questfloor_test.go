package handlers

import (
	"testing"
	"time"

	"github.com/eqoa/server/internal/entity"
)

type trialHallGround struct{}

func (trialHallGround) Floor(_ uint8, _, _, _ float32) (float32, bool) { return 37, true }

func TestTrialFloorScope(t *testing.T) {
	for _, c := range [][2]int{{101195, 3}, {101312, 2}, {101353, 2}, {101354, 2}, {101354, 3}, {101354, 6}, {101354, 7}, {101360, 2}, {101374, 2}} {
		if !trialFloorStep(c[0], c[1]) {
			t.Fatalf("missing trial %v", c)
		}
	}
	for _, c := range [][2]int{{101377, 5}, {101312, 3}, {101354, 4}, {101196, 3}, {81, 2}} {
		if trialFloorStep(c[0], c[1]) {
			t.Fatalf("unrelated step %v", c)
		}
	}
}

func TestTrialFloorEndurance(t *testing.T) {
	f := newQuestFixture(t)
	f.tw.w.SetGround(trialHallGround{})
	p := f.tw.p
	p.HP, p.MaxHP, p.X, p.Y, p.Z = 100, 100, 100, 54, 100
	f.tw.add(5, &entity.NPC{ServerID: 707, Name: "thoughtbleeder", MaxHP: 100, SpawnX: 101, SpawnY: 37, SpawnZ: 101})
	f.exec("INSERT INTO quests (questid,name,enabled,giver) VALUES(101312,'Endurance',1,'Malsis')")
	f.exec(`INSERT INTO queststeps (questid,step,kind,count,journal,world,x,y,z,radius,height,events) VALUES
        (101312,1,'reach',1,'Reach the hall.',0,100,37,100,12,4,''),
        (101312,2,'survive',5,'Stay in the hall.',0,100,37,100,30,4,
        '[{"on":"start","do":"spawn","npc":"thoughtbleeder","hostile":true,"count":6,"keep":true}]'),
        (101312,3,'talk',1,'Done.',0,0,0,0,0,0,'')`)
	f.qe.Reload()
	if _, err := f.qe.SetCharacterQuest(f.sid, 101312, QuestGive, 0); err != nil {
		t.Fatal(err)
	}
	check := func(wantStep, wantLive int) {
		t.Helper()
		live := 0
		for _, n := range f.tw.w.NPCs {
			if n.QuestSpawn && !n.Dead {
				if n.Y != 37 || n.SpawnY != 37 {
					t.Fatalf("thoughtbleeder at %g (home %g), want the hallway floor", n.Y, n.SpawnY)
				}
				live++
			}
		}
		if step, _ := f.progress(101312); step != wantStep || live != wantLive {
			t.Fatalf("step %d with %d active, want %d with %d", step, live, wantStep, wantLive)
		}
	}
	clear := func() {
		for _, n := range f.tw.w.NPCs {
			if n.QuestSpawn {
				n.Dead, n.DeathTime, n.CorpseGone = true, time.Now(), time.Now()
			}
		}
	}
	f.qe.checkReach()
	check(1, 0)
	p.Y = 36.875
	f.qe.checkReach()
	check(2, 6)
	clear()
	p.Y = 54
	f.qe.checkSurvive()
	check(2, 0)
	p.Y = 36.875
	f.qe.checkSurvive()
	check(2, 6)
	clear()
	p.Y = 54
	for i := 0; i < 4; i++ {
		f.qe.checkSurvive()
	}
	check(2, 0)
	p.Y = 36.875
	f.qe.checkSurvive()
	check(3, 0)
}
