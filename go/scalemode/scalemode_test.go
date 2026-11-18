package scalemode

import "testing"

func TestByTags(t *testing.T) {
	if got := ByTags(nil); len(got) != 63 {
		t.Errorf("no tags: %d", len(got))
	}
	if got := ByTags([]string{"melodic-minor"}); len(got) != 7 {
		t.Errorf("melodic-minor: %d", len(got))
	}
	penta := ByTags([]string{"pentatonic", "chinese"})
	want := []string{"GONG", "SHANG", "JUE", "ZHI", "YU"}
	if len(penta) != len(want) {
		got := []string{}
		for _, x := range penta {
			got = append(got, x.Id)
		}
		t.Fatalf("penta-cn: %v", got)
	}
	for i := range want {
		if penta[i].Id != want[i] {
			t.Errorf("penta[%d]: %s", i, penta[i].Id)
		}
	}
}

func TestMetaById(t *testing.T) {
	m, err := MetaById("LYDIAN")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tag := range m.Tags {
		if tag == "#4" {
			found = true
		}
	}
	if !found {
		t.Errorf("LYDIAN tags: %v", m.Tags)
	}
	if _, err := MetaById("NOPE"); err == nil || err.Error() != "Scale mode not found: NOPE" {
		t.Errorf("err: %v", err)
	}
}

func TestAllMetaList(t *testing.T) {
	all := AllMetaList()
	if len(all) != 63 {
		t.Fatalf("len: %d", len(all))
	}
	if all[0].Id != "NATURAL_MAJOR" {
		t.Errorf("first: %s", all[0].Id)
	}
}
