package scale

import (
	"testing"

	"github.com/guohub8080/music12/go/v5/find"
)

func expectEq(t *testing.T, label string, got, want interface{}) {
	t.Helper()
	gs, gok := got.([]int)
	ws, wok := want.([]int)
	if gok && wok {
		if len(gs) != len(ws) {
			t.Errorf("%s: got %v want %v", label, gs, ws)
			return
		}
		for i := range gs {
			if gs[i] != ws[i] {
				t.Errorf("%s: got %v want %v", label, gs, ws)
				return
			}
		}
		return
	}
	if got != want {
		t.Errorf("%s: got %v want %v", label, got, want)
	}
}

func ints(a []int) []int { return a }

func TestScaleBasicVectors(t *testing.T) {
	cm, err := NewScale(0, "NATURAL_MAJOR")
	if err != nil {
		t.Fatal(err)
	}
	expectEq(t, "ids", ints(cm.PianoKeyIds()), ints([]int{0, 2, 4, 5, 7, 9, 11}))
	expectEq(t, "modeName", cm.ModeName(), "自然大调")
	expectEq(t, "type", cm.Type(), "major")
	expectEq(t, "simple", cm.SimpleDescription(), "C4,D4,E4,F4,G4,A4,B4")
	expectEq(t, "d2pk5", cm.DegreeToPianoKeyIdAt(5), 7)
	expectEq(t, "pk2d4", cm.PianoKeyIdToDegreeAt(4), 3)
	expectEq(t, "pk2d1", cm.PianoKeyIdToDegreeAt(1), -1)
	expectEq(t, "natN", cm.NaturalNotesNum(), 6)
	expectEq(t, "altN", cm.AlteredNotesNum(), 0)
	expectEq(t, "sfN", cm.SharpOrFlatNotesNum(), 0)
	expectEq(t, "dsfN", cm.DoubleSharpOrFlatNotesNum(), 0)
	expectEq(t, "isTonicReplaced", cm.IsTonicReplaced(), false)
	expectEq(t, "has4", cm.HasPianoKeyId(4), true)
	expectEq(t, "has1", cm.HasPianoKeyId(1), false)
	expectEq(t, "degOf4", cm.GetDegreeByPianoKeyId(4), 3)
	d, a, ok := cm.GetDegreeAndAlter(4)
	expectEq(t, "dAndA ok", ok, true)
	expectEq(t, "dAndA d", d, 3)
	expectEq(t, "dAndA a", a, 0)
	if _, err := cm.GetPianoKeyIdByDegree(8); err == nil || err.Error() != "Degree 8 not found in scale" {
		t.Errorf("deg8 err: %v", err)
	}
	expectEq(t, "alterByDeg5", cm.GetAlterByDegree(5), 0)
}

func TestScaleChordLists(t *testing.T) {
	cm, _ := NewScale(0, "NATURAL_MAJOR")
	c3, err := cm.Chord3OfDegreesList()
	if err != nil {
		t.Fatal(err)
	}
	want3 := []string{"Cmaj3", "Dmin3", "Emin3", "Fmaj3", "Gmaj3", "Amin3", "Bdim3"}
	if len(c3) != len(want3) {
		t.Fatalf("chord3 len %d", len(c3))
	}
	for i := range want3 {
		expectEq(t, "chord3["+string(rune('0'+i))+"]", c3[i], want3[i])
	}
	c7, _ := cm.Chord7OfDegreesList()
	want7 := []string{"Cmaj7", "Dmin7", "Emin7", "Fmaj7", "Gdom7", "Amin7", "Bhalfdim7"}
	for i := range want7 {
		expectEq(t, "chord7", c7[i], want7[i])
	}
	r5, _ := cm.GetScaleDegreeChord7(5)
	if len(r5) < 1 || r5[0].Entry.FormulaId != "dom7" || r5[0].Entry.PianoKeyIdRoot != 7 || r5[0].ChordName != "Gdom7" {
		t.Errorf("degChord7_5 first: %+v", r5[0].Entry)
	}
	if len(r5) < 2 || r5[1].Entry.FormulaId != "spset-german_sixth" {
		t.Errorf("degChord7_5 second: %+v", len(r5))
	}
	if _, err := cm.GetScaleDegreeChord3(9); err == nil || err.Error() != "scaleDegree must be between 1 and 7" {
		t.Errorf("deg9 err: %v", err)
	}
}

func TestScalePentatonic(t *testing.T) {
	gong, err := NewScale(0, "GONG")
	if err != nil {
		t.Fatal(err)
	}
	expectEq(t, "GONG ids", ints(gong.PianoKeyIds()), ints([]int{0, 2, 4, 7, 9}))
	expectEq(t, "GONG d2pk4", gong.DegreeToPianoKeyIdAt(4), -1)
	// noteByIntervalNum: 4/7 缺度 null
	if _, _, ok := gong.GetNoteByIntervalNum(4); ok {
		t.Error("GONG num4 should be null")
	}
	if _, _, ok := gong.GetNoteByIntervalNum(7); ok {
		t.Error("GONG num7 should be null")
	}
	pk, oct, ok := gong.GetNoteByIntervalNum(8)
	expectEq(t, "GONG num8 ok", ok, true)
	expectEq(t, "GONG num8 pk", pk, 0)
	expectEq(t, "GONG num8 oct", oct, 1)
	// 跨八度九音
	pk9, oct9, ok9 := func() (int, int, bool) {
		s, _ := NewScale(0, "NATURAL_MAJOR")
		return s.GetNoteByIntervalNum(9)
	}()
	expectEq(t, "cm num9 ok", ok9, true)
	expectEq(t, "cm num9 pk", pk9, 2)
	expectEq(t, "cm num9 oct", oct9, 1)
	// noteByDegree 缺度抛错
	if _, err := gong.GetNoteByDegree(4); err == nil || err.Error() != "Degree 4 not found in scale" {
		t.Errorf("gong deg4 err: %v", err)
	}
	// 顺阶三和弦（五音模长回绕）
	g3, _ := gong.Chord3OfDegreesList()
	wantG3 := []string{"Cmaj3add6", "Ddom7sus4", "Edom7sus4", "Gsus2", "Amin3"}
	for i := range wantG3 {
		expectEq(t, "gong chord3", g3[i], wantG3[i])
	}
}

func TestScaleSpelling(t *testing.T) {
	csm, _ := NewScale(1, "NATURAL_MAJOR")
	sum, err := csm.GetAlterSum("C")
	if err != nil {
		t.Fatal(err)
	}
	expectEq(t, "k1 C sum", sum, 7)
	sumD, _ := csm.GetAlterSum("D")
	expectEq(t, "k1 D sum", sumD, -5)
	sumDm1, _ := csm.GetAlterSum("D", -1)
	expectEq(t, "k1 D-1 sum", sumDm1, -5)
	ts, _ := csm.GetAlterTimesSum("C")
	expectEq(t, "k1 C times", ts, 7)
	root, err := csm.GetEqualRootNote("C")
	if err != nil {
		t.Fatal(err)
	}
	expectEq(t, "k1 equalRoot", root.SimpleDescription(), "D♭4")
	if _, err := csm.GetAlterSum("E"); err == nil {
		t.Error("k1 E should throw")
	} else {
		want := "Scale spelling E♭♭♭ not in baked instances (excluded at generation for ≥3 double accidentals; an enharmonic root spelling exists — try another step letter)"
		expectEq(t, "k1 E msg", err.Error(), want)
	}
	dsm, _ := NewScale(3, "NATURAL_MAJOR")
	if _, err := dsm.GetAlterSum("D"); err != nil {
		t.Error("k3 D should succeed (D♯ 9♯)")
	} else {
		s9, _ := dsm.GetAlterSum("D")
		expectEq(t, "k3 D sum", s9, 9)
	}
	if _, err := dsm.GetAlterSum("E", 0); err == nil {
		t.Error("k3 E0 should throw")
	}
	sEm1, _ := dsm.GetAlterSum("E", -1)
	expectEq(t, "k3 E-1 sum", sEm1, -3)
}

func TestScaleErrors(t *testing.T) {
	if _, err := NewScale(12, "NATURAL_MAJOR"); err == nil || err.Error() != "rootPianoKeyId must be between 0 and 11" {
		t.Errorf("bad root: %v", err)
	}
	if _, err := NewScale(0, "NOPE"); err == nil || err.Error() != "Scale not found: rootPianoKeyId=0, scaleModeId=NOPE" {
		t.Errorf("bad mode: %v", err)
	}
}

func TestModeKeyHelpers(t *testing.T) {
	n, err := GetModeNameByModeKey("MAJ")
	if err != nil {
		t.Fatal(err)
	}
	expectEq(t, "MAJ name", n, "自然大调")
	n2, _ := GetModeNameByModeKey("DORIAN")
	expectEq(t, "DOR name", n2, "Dorian")
	tp, _ := GetModeTypeByModeKey("MIN")
	expectEq(t, "MIN type", tp, "minor")
	il, _ := GetIntervalListByModeKey("NATURAL_MAJOR")
	if len(il) != 6 || il[0].Type != "maj" || il[0].Num != 2 || il[3].Type != "p" {
		t.Errorf("intervalList: %+v", il)
	}
	if _, err := GetModeNameByModeKey("XX"); err == nil || err.Error() != "Invalid modeKey: "+"\"XX\""+"." {
		t.Errorf("invalid modeKey: %v", err)
	}
	if _, err := GetScaleModeMetaById("NOPE"); err == nil || err.Error() != "Scale mode not found: NOPE" {
		t.Errorf("metaById: %v", err)
	}
	metas, _ := GetScaleModeMetaById("GONG")
	expectEq(t, "GONG meta count", len(metas), 12)
}

var _ = find.FindChord
