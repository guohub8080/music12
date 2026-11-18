package scalemode

import (
	"testing"

	"github.com/guohub8080/music12/go/v5/data"
)

// TestGroupsCoverage — 组内 id 必须全在 63 条定义表内（漂移防线）。
func TestGroupsCoverage(t *testing.T) {
	defined := map[string]bool{}
	for i := range data.ScaleModes {
		defined[data.ScaleModes[i].Id] = true
	}
	for name, ids := range Groups {
		for _, id := range ids {
			if !defined[id] {
				t.Errorf("group %s: id %s not in ScaleModes", name, id)
			}
		}
	}
}

// TestIdsAndGroupOf — 定义序 + 归属查询。
func TestIdsAndGroupOf(t *testing.T) {
	ids := Ids()
	if len(ids) != 63 {
		t.Fatalf("Ids len = %d want 63", len(ids))
	}
	if ids[0] != "NATURAL_MAJOR" {
		t.Errorf("Ids[0] = %s want NATURAL_MAJOR", ids[0])
	}
	g := GroupOf("ALTERED")
	if len(g) != 1 || g[0] != "MELODIC_MINOR" {
		t.Errorf("GroupOf(ALTERED) = %v want [MELODIC_MINOR]", g)
	}
	g = GroupOf("WHOLE_TONE")
	if len(g) != 1 || g[0] != "SYMMETRIC_HEXATONIC" {
		t.Errorf("GroupOf(WHOLE_TONE) = %v", g)
	}
	g = GroupOf("IONIAN")
	if len(g) != 1 || g[0] != "DIATONIC" {
		t.Errorf("GroupOf(IONIAN) = %v want [DIATONIC]", g)
	}
	if len(GroupOf("NOPE")) != 0 {
		t.Errorf("GroupOf(NOOPE) should be empty")
	}
}
