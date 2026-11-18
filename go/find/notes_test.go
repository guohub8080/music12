package find

import "testing"

func TestFindNotesInScales(t *testing.T) {
	results := FindNotesInScales([]int{0, 4, 7}, nil)
	if len(results) == 0 {
		t.Fatal("C-E-G should match scales")
	}
	for _, r := range results {
		if len(r.NoteDegrees) != 3 {
			t.Fatalf("noteDegrees len %d", len(r.NoteDegrees))
		}
	}
	if r := FindNotesInScales([]int{0, 4, 7}, &NotesInScalesOptions{ScaleModeIds: []string{"NATURAL_MAJOR"}}); len(r) > len(results) {
		t.Error("filter should narrow")
	}
	if r := FindNotesInScales([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, nil); len(r) != 0 {
		t.Errorf("all 12 keys: %d", len(r))
	}
	// C-E-G 在 C 大调的度数 1/3/5
	var cm *NotesInScale
	for i := range results {
		if results[i].Instance.PianoKeyIdRoot == 0 && modeIdOf(results[i].Instance) == "NATURAL_MAJOR" {
			cm = &results[i]
		}
	}
	if cm == nil {
		t.Fatal("C major not in results")
	}
	if cm.NoteDegrees[0].Degree != 1 || cm.NoteDegrees[1].Degree != 3 || cm.NoteDegrees[2].Degree != 5 {
		t.Errorf("degrees: %+v", cm.NoteDegrees)
	}
}

func TestAreNotesInScale(t *testing.T) {
	if !AreNotesInScale([]int{0, 4, 7}, 0, "NATURAL_MAJOR") {
		t.Error("C-E-G in C major")
	}
	if AreNotesInScale([]int{0, 3, 7}, 0, "NATURAL_MAJOR") {
		t.Error("C-Eb-G not in C major")
	}
	// C-E-G 也都在 F 大调音集内（F 大调含 C、E）
	if !AreNotesInScale([]int{0, 4, 7}, 5, "NATURAL_MAJOR") {
		t.Error("C-E-G should be in F major")
	}
	// 半音簇不属于任何大调
	if AreNotesInScale([]int{0, 1, 4}, 0, "NATURAL_MAJOR") {
		t.Error("C-C#-E not in any major")
	}
}

func TestFindNoteDegreeInAllScales(t *testing.T) {
	results := FindNoteDegreeInAllScales(0, nil)
	if len(results) == 0 {
		t.Fatal("C should have degrees")
	}
	for _, r := range results {
		if r.Instance.PianoKeyIdRoot == 0 && modeIdOf(r.Instance) == "NATURAL_MAJOR" {
			t.Fatal("root-as-tonic scales must be excluded")
		}
	}
}

func TestFindNoteDegreeInScale(t *testing.T) {
	if d, ok := FindNoteDegreeInScale(4, 0, "NATURAL_MAJOR"); !ok || d != 3 {
		t.Errorf("E in C major: %d %v", d, ok)
	}
	if _, ok := FindNoteDegreeInScale(1, 0, "NATURAL_MAJOR"); ok {
		t.Error("C# not in C major")
	}
	if d, ok := FindNoteDegreeInScale(7, 0, "NATURAL_MAJOR"); !ok || d != 5 {
		t.Errorf("G in C major: %d %v", d, ok)
	}
}

func TestFindScaleByDegreePositions(t *testing.T) {
	r := FindScaleByDegreePositions([]DegreePositionConstraint{
		{PianoKeyId: 0, As: 1},
		{PianoKeyId: 4, As: 3},
	})
	if len(r) == 0 {
		t.Fatal("no matches")
	}
	has := func(mode string) bool {
		for _, x := range r {
			if x.ScaleModeId == mode && x.RootNotePianoKey == 0 {
				return true
			}
		}
		return false
	}
	if !has("NATURAL_MAJOR") || !has("LYDIAN") {
		t.Error("C major / Lydian expected")
	}
	rMin := FindScaleByDegreePositions([]DegreePositionConstraint{
		{PianoKeyId: 0, As: 1},
		{PianoKeyId: 3, As: 3},
	})
	minorOK, majorOK := false, false
	for _, x := range rMin {
		if x.ScaleModeId == "NATURAL_MINOR" {
			minorOK = true
		}
		if x.ScaleModeId == "NATURAL_MAJOR" {
			majorOK = true
		}
	}
	if !minorOK || majorOK {
		t.Errorf("minor=%v major=%v", minorOK, majorOK)
	}
	r10 := FindScaleByDegreePositions([]DegreePositionConstraint{
		{PianoKeyId: 0, As: 1},
		{PianoKeyId: 4, As: 10},
	})
	found := false
	for _, x := range r10 {
		if x.ScaleModeId == "NATURAL_MAJOR" && x.RootNotePianoKey == 0 {
			found = true
		}
	}
	if !found {
		t.Error("compound degree 10 should normalize to 3")
	}
	if r := FindScaleByDegreePositions(nil); len(r) != 0 {
		t.Error("no constraints → empty")
	}
}
