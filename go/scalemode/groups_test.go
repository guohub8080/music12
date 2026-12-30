package scalemode

import (
	"testing"

	"github.com/guohub8080/music12/go/v6/data"
)

// TestGroupsCoverage — 组内 id 必须全在 45 条唯一结构表内且并集恰为 45（漂移防线）。
func TestGroupsCoverage(t *testing.T) {
	defined := map[string]bool{}
	for i := range data.ScaleModes {
		defined[data.ScaleModes[i].Id] = true
	}
	covered := map[string]bool{}
	for name, ids := range Groups {
		for _, id := range ids {
			if !defined[id] {
				t.Errorf("group %s: id %s not in ScaleModes", name, id)
			}
			if covered[id] {
				t.Errorf("duplicate mode %s across Groups", id)
			}
			covered[id] = true
		}
	}
	if len(covered) != 45 {
		t.Errorf("Groups union len = %d, want 45", len(covered))
	}
}

// TestIdsAndGroupOf — 定义序 + 归属查询（兼容 63 档案 ID）。
func TestIdsAndGroupOf(t *testing.T) {
	ids := Ids()
	if len(ids) != 45 {
		t.Fatalf("Ids len = %d want 45", len(ids))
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
		t.Errorf("GroupOf(NOPE) should be empty")
	}
}
