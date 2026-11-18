package keysig

import "testing"

func TestAlterStepList(t *testing.T) {
	cases := []struct {
		num  int
		want []string
	}{
		{1, []string{"F"}},
		{2, []string{"F", "C"}},
		{3, []string{"F", "C", "G"}},
		{7, []string{"F", "C", "G", "D", "A", "E", "B"}},
		{-1, []string{"B"}},
		{-2, []string{"B", "E"}},
		{-3, []string{"B", "E", "A"}},
		{-7, []string{"B", "E", "A", "D", "G", "C", "F"}},
		{0, []string{}},
	}
	for _, c := range cases {
		got, err := GetAlterStepListByNum(c.num)
		if err != nil {
			t.Fatalf("num %d: %v", c.num, err)
		}
		if len(got) != len(c.want) {
			t.Fatalf("num %d: %v", c.num, got)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("num %d[%d]: %s want %s", c.num, i, got[i], c.want[i])
			}
		}
	}
	if _, err := GetAlterStepListByNum(8); err == nil || err.Error() != "Invalid num: must be between -7 and 7." {
		t.Errorf("num 8: %v", err)
	}
	if _, err := GetAlterStepListByNum(-8); err == nil {
		t.Error("num -8 should throw")
	}
}

func TestScaleByStaveAlters(t *testing.T) {
	r0, _ := GetScaleByStaveAlters(0)
	if len(r0) != 2 || r0[0].RawNoteStep != "C" || r0[0].Mode != "major" || r0[1].RawNoteStep != "A" || r0[1].Mode != "minor" {
		t.Errorf("alter 0: %+v", r0)
	}
	r1, _ := GetScaleByStaveAlters(1)
	if len(r1) != 2 {
		t.Fatalf("alter 1 len %d", len(r1))
	}
	r6, _ := GetScaleByStaveAlters(6)
	if len(r6) != 2 {
		t.Fatalf("alter 6 len %d", len(r6))
	}
	r7, _ := GetScaleByStaveAlters(7)
	found := false
	for _, x := range r7 {
		if x.RawNoteStep == "C" && x.RawNoteAlter == 1 && x.Mode == "major" {
			found = true
		}
	}
	if !found {
		t.Error("7# should contain C# major")
	}
	rm7, _ := GetScaleByStaveAlters(-7)
	foundB := false
	for _, x := range rm7 {
		if x.RawNoteStep == "C" && x.RawNoteAlter == -1 && x.Mode == "major" {
			foundB = true
		}
	}
	if !foundB {
		t.Error("7b should contain Cb major")
	}
	if _, err := GetScaleByStaveAlters(8); err == nil || err.Error() != "Invalid staveAlter: must be between -7 and 7." {
		t.Errorf("8: %v", err)
	}
	if _, err := GetScaleByStaveAlters(-8); err == nil {
		t.Error("-8 should throw")
	}
}

func TestStaveAlterByNote(t *testing.T) {
	cases := []struct {
		step     string
		alter    int
		mode     string
		wantStep string
		wantSig  int
	}{
		{"C", 0, "major", "C", 0},
		{"G", 0, "major", "G", 1},
		{"F", 0, "major", "F", -1},
		{"F", 1, "major", "F", 6},
		{"G", 1, "minor", "G", 5},
		{"C", 1, "major", "C", 7},
		{"B", -1, "major", "B", -2},
		{"E", -1, "major", "E", -3},
		{"A", -1, "major", "A", -4},
		{"C", -1, "major", "C", -7},
	}
	for _, c := range cases {
		rows, err := GetStaveAlterByNote(c.step, c.alter)
		if err != nil {
			t.Fatalf("%s%d: %v", c.step, c.alter, err)
		}
		found := false
		for _, x := range rows {
			if x.RawNoteStep == c.step && x.RawNoteAlter == c.alter && x.Mode == c.mode {
				if x.RawStaveAlters == c.wantSig {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s%d %s: signature %d not found", c.step, c.alter, c.mode, c.wantSig)
		}
	}
	if _, err := GetStaveAlterByNote("H", 0); err == nil {
		t.Error("H should throw")
	}
}

func TestCircleNavigation(t *testing.T) {
	am, _ := GetRelativeMinor("C", 0)
	if am.Step != "A" || am.Alter != 0 || am.StaveAlters != 0 {
		t.Errorf("relMinor C: %+v", am)
	}
	C, _ := GetRelativeMajor("A", 0)
	if C.Step != "C" || C.StaveAlters != 0 {
		t.Errorf("relMajor A: %+v", C)
	}
	E, _ := GetRelativeMajor("C", 1)
	if E.Step != "E" || E.Alter != 0 || E.StaveAlters != 4 {
		t.Errorf("relMajor c#: %+v", E)
	}
	bs, _ := GetRelativeMinor("D", 1)
	if bs.Step != "B" || bs.Alter != 1 || bs.StaveAlters != 9 {
		t.Errorf("relMinor D#: %+v", bs)
	}
	db, _ := GetEnharmonicKey("C", 1)
	if db.Step != "D" || db.Alter != -1 {
		t.Errorf("enharmonic C#: %+v", db)
	}
	cb, _ := GetEnharmonicKey("B", 0)
	if cb.Step != "C" || cb.Alter != -1 {
		t.Errorf("enharmonic B: %+v", cb)
	}
	e, _ := GetEnharmonicKey("E", 0)
	if e.Step != "F" || e.Alter != -1 {
		t.Errorf("enharmonic E: %+v", e)
	}
	n, _ := GetNeighborKeys("C", 0)
	if n.Dominant.Step != "G" || n.Dominant.StaveAlters != 1 {
		t.Errorf("dominant: %+v", n.Dominant)
	}
	if n.Subdominant.Step != "F" || n.Subdominant.StaveAlters != -1 {
		t.Errorf("subdominant: %+v", n.Subdominant)
	}
}

func TestKeySignatureDistance(t *testing.T) {
	c := KeyPoint{Step: "C", Alter: 0}
	a := KeyPoint{Step: "A", Alter: 0}
	g := KeyPoint{Step: "G", Alter: 0}
	eb := KeyPoint{Step: "E", Alter: -1}
	cb := KeyPoint{Step: "C", Alter: -1}
	if d, _ := GetKeySignatureDistance(c, a); d != 3 {
		t.Errorf("C→A: %d", d)
	}
	if d, _ := GetKeySignatureDistance(c, g); d != 1 {
		t.Errorf("C→G: %d", d)
	}
	if d, _ := GetKeySignatureDistanceWithDirection(c, eb, false); d != 3 {
		t.Errorf("C→Eb desc: %d", d)
	}
	if d, _ := GetKeySignatureDistance(c, eb); d != 9 {
		t.Errorf("C→Eb asc: %d", d)
	}
	if d, _ := GetKeySignatureDistanceWithDirection(c, cb, false); d != 7 {
		t.Errorf("C→Cb desc: %d", d)
	}
	if d, _ := GetKeySignatureDistance(c, cb); d != 5 {
		t.Errorf("C→Cb asc: %d", d)
	}
	if d, _ := GetKeySignatureDistance(c, c); d != 0 {
		t.Errorf("C→C: %d", d)
	}
	if d, _ := GetKeySignatureDistanceWithDirection(g, c, false); d != 1 {
		t.Errorf("G→C desc: %d", d)
	}
	if _, err := GetRelativeMinor("H", 0); err == nil {
		t.Error("H should throw")
	}
	if _, err := GetKeySignatureDistance(KeyPoint{Step: "C", Alter: 3}, KeyPoint{Step: "D", Alter: 0}); err == nil {
		t.Error("alter 3 should throw")
	}
}
