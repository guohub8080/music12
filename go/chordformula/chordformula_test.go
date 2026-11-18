package chordformula

import "testing"

func TestByTags(t *testing.T) {
	if got := ByTags(nil); len(got) != 97 {
		t.Errorf("no tags: %d", len(got))
	}
	dom := ByTags([]string{"dom", "altered"})
	if len(dom) == 0 {
		t.Fatal("dom+altered empty")
	}
	for _, f := range dom {
		if !hasAllTags(f.Tags, []string{"dom"}) {
			t.Errorf("%s missing dom", f.Id)
		}
	}
	sus := ByTags([]string{"sus"})
	if len(sus) != 14 {
		t.Errorf("sus family: %d", len(sus))
	}
	// 交集语义：不存在的标签 → 空
	if got := ByTags([]string{"no-such-tag"}); len(got) != 0 {
		t.Errorf("bogus tag: %d", len(got))
	}
}

func TestMetaById(t *testing.T) {
	m, err := MetaById("dom7")
	if err != nil {
		t.Fatal(err)
	}
	if m.CnName != "属七" || m.ScoreDisplay != "7" {
		t.Errorf("dom7 meta: %+v", m)
	}
	if _, err := MetaById("NOPE"); err == nil || err.Error() != "Chord formula not found: NOPE" {
		t.Errorf("err: %v", err)
	}
}

func TestAllMetaList(t *testing.T) {
	all := AllMetaList()
	if len(all) != 97 {
		t.Fatalf("len: %d", len(all))
	}
	if all[0].Id != "maj3" {
		t.Errorf("first: %s", all[0].Id)
	}
}
