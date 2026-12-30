package scalemode

import "testing"

func TestByTags(t *testing.T) {
	if got := ByTags(nil); len(got) != 45 {
		t.Errorf("no tags: got %d, want 45", len(got))
	}
	if got := ByTags([]string{"melodic-minor"}); len(got) != 7 {
		t.Errorf("melodic-minor unique structures: got %d, want 7", len(got))
	}
	penta := ByTags([]string{"pentatonic", "chinese"})
	want := []string{"GONG", "SHANG", "JUE", "ZHI", "YU"}
	if len(penta) != len(want) {
		t.Fatalf("penta-cn len = %d, want %d", len(penta), len(want))
	}
	for i := range want {
		if penta[i].Id != want[i] {
			t.Errorf("penta[%d]: %s", i, penta[i].Id)
		}
	}
}

func TestMetaByIdAndProfiles(t *testing.T) {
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
	// Resolve profile ID -> canonical mode
	if id, err := ResolveScaleModeId("IONIAN"); err != nil || id != "NATURAL_MAJOR" {
		t.Fatalf("ResolveScaleModeId(IONIAN) = (%q, %v)", id, err)
	}
	if id, err := ResolveScaleModeId("YA_YUE_YU"); err != nil || id != "DORIAN" {
		t.Fatalf("ResolveScaleModeId(YA_YUE_YU) = (%q, %v)", id, err)
	}
	if id, err := ResolveScaleModeId("MELODIC_MINOR"); err != nil || id != "MELODIC_MINOR_ASCENDING" {
		t.Fatalf("ResolveScaleModeId(MELODIC_MINOR) = (%q, %v)", id, err)
	}
	if id, err := ResolveScaleModeId("MELODIC_MINOR_DESCENDING"); err != nil || id != "NATURAL_MINOR" {
		t.Fatalf("ResolveScaleModeId(MELODIC_MINOR_DESCENDING) = (%q, %v)", id, err)
	}
	if id, err := ResolveScaleModeId("MELODIC_MAJOR_ASCENDING"); err != nil || id != "NATURAL_MAJOR" {
		t.Fatalf("ResolveScaleModeId(MELODIC_MAJOR_ASCENDING) = (%q, %v)", id, err)
	}

	profiles, err := GetScaleProfiles("DORIAN")
	if err != nil || len(profiles) != 4 {
		t.Fatalf("DORIAN profiles len = %d, err = %v", len(profiles), err)
	}
	yyu, err := GetScaleProfileById("YA_YUE_YU")
	if err != nil {
		t.Fatal(err)
	}
	if yyu.CanonicalModeId != "DORIAN" || yyu.System != string(SystemChineseYaYue) {
		t.Fatalf("YA_YUE_YU profile = %+v", yyu)
	}
	// Check degree 6 (变徵 -> passing -> 7)
	foundDeg6 := false
	for _, dp := range yyu.Degrees {
		if dp.Degree == 6 {
			foundDeg6 = true
			if dp.Role != RolePassing || dp.Label != "变徵" || dp.TendencyTo != 7 {
				t.Fatalf("YA_YUE_YU deg6 = %+v", dp)
			}
		}
	}
	if !foundDeg6 {
		t.Fatal("YA_YUE_YU degree 6 missing")
	}

	if _, err := MetaById("NOPE"); err == nil {
		t.Error("NOPE should fail")
	}
	if len(AllProfiles()) != 63 {
		t.Fatalf("AllProfiles len = %d, want 63", len(AllProfiles()))
	}
}

func TestAllMetaList(t *testing.T) {
	all := AllMetaList()
	if len(all) != 45 {
		t.Fatalf("len: %d, want 45", len(all))
	}
	if all[0].Id != "NATURAL_MAJOR" {
		t.Errorf("first: %s", all[0].Id)
	}
}
