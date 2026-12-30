package scale

import (
	"reflect"
	"strings"
	"testing"
)

func intPtr(v int) *int { return &v }

func TestScaleLayer2Basics(t *testing.T) {
	cm, err := New(0, "NATURAL_MAJOR")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cm.PianoKeyIds(), []int{0, 2, 4, 5, 7, 9, 11}) {
		t.Errorf("ids = %v", cm.PianoKeyIds())
	}
	if cm.ModeName() != "自然大调" || cm.TonicQuality() != "major" || cm.KeyMask() != 2741 {
		t.Errorf("meta: name=%q q=%q mask=%d", cm.ModeName(), cm.TonicQuality(), cm.KeyMask())
	}
	if cm.DegreeToPianoKeyIdAt(5) != 7 || cm.PianoKeyIdToDegreeAt(4) != 3 || cm.PianoKeyIdToDegreeAt(1) != -1 {
		t.Error("degree/pk lookup mismatch")
	}
	if !cm.HasPianoKeyId(4) || cm.HasPianoKeyId(1) || cm.GetDegreeByPianoKeyId(4) != 3 {
		t.Error("HasPianoKeyId / GetDegreeByPianoKeyId mismatch")
	}
	d, a, ok := cm.GetDegreeAndAlter(4)
	if !ok || d != 3 || a != 0 {
		t.Errorf("GetDegreeAndAlter(4) = (%d, %d, %v)", d, a, ok)
	}
	if _, err := cm.GetPianoKeyIdByDegree(8); err == nil || err.Error() != "Degree 8 not found in scale" {
		t.Errorf("deg8 err = %v", err)
	}

	// Profile alias resolves to canonical ScaleModeId while preserving active ProfileId
	ion, err := New(0, "IONIAN")
	if err != nil {
		t.Fatal(err)
	}
	if ion.ScaleModeId() != "NATURAL_MAJOR" || ion.ProfileId() != "IONIAN" || len(ion.Profiles()) != 4 {
		t.Fatalf("IONIAN: mode=%s profile=%s profiles=%d", ion.ScaleModeId(), ion.ProfileId(), len(ion.Profiles()))
	}
}

func TestScaleChordLists(t *testing.T) {
	cm, _ := New(0, "NATURAL_MAJOR")
	c3, err := cm.Chord3OfDegreesList()
	if err != nil {
		t.Fatal(err)
	}
	want3 := []string{"Cmaj3", "Dmin3", "Emin3", "Fmaj3", "Gmaj3", "Amin3", "Bdim3"}
	if !reflect.DeepEqual(c3, want3) {
		t.Errorf("chord3 = %v, want %v", c3, want3)
	}
	c7, err := cm.Chord7OfDegreesList()
	if err != nil {
		t.Fatal(err)
	}
	want7 := []string{"Cmaj7", "Dmin7", "Emin7", "Fmaj7", "Gdom7", "Amin7", "Bhalfdim7"}
	if !reflect.DeepEqual(c7, want7) {
		t.Errorf("chord7 = %v, want %v", c7, want7)
	}
	r7, err := cm.GetScaleDegreeChord7(7)
	if err != nil || len(r7) < 2 {
		t.Fatalf("deg7 chord7: %+v err=%v", r7, err)
	}
	if r7[0].ChordName != "Bhalfdim7" || !r7[0].IsRootPosition || r7[0].BassPianoKeyId != 11 {
		t.Fatalf("deg7 first reading: %+v", r7[0])
	}
	if r7[1].IsRootPosition || !r7[1].IsInversion {
		t.Fatalf("deg7 second reading should be inversion: %+v", r7[1])
	}
}

func TestScalePentatonic(t *testing.T) {
	gong, err := New(0, "GONG")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gong.PianoKeyIds(), []int{0, 2, 4, 7, 9}) || gong.DegreeToPianoKeyIdAt(4) != -1 {
		t.Fatalf("GONG ids=%v d4=%d", gong.PianoKeyIds(), gong.DegreeToPianoKeyIdAt(4))
	}
	if _, _, ok := gong.GetNoteByIntervalNum(4); ok {
		t.Error("GONG num 4 should be missing")
	}
	if _, _, ok := gong.GetNoteByIntervalNum(11); ok {
		t.Error("GONG num 11 should be missing")
	}
	pk, oct, ok := gong.GetNoteByIntervalNum(8)
	if !ok || pk != 0 || oct != 1 {
		t.Errorf("GONG num 8 = (%d, %d, %v)", pk, oct, ok)
	}
	g3, err := gong.Chord3OfDegreesList()
	if err != nil {
		t.Fatal(err)
	}
	wantG3 := []string{"Cmaj6", "Ddom7sus4", "Edom7sus4", "Gsus4add6", "Adom7sus4"}
	if !reflect.DeepEqual(g3, wantG3) {
		t.Errorf("gong chord3 = %v, want %v", g3, wantG3)
	}
}

func TestScaleSpellingLayer3(t *testing.T) {
	// Key 1 NATURAL_MAJOR: preferred Db (-5), sharp C# (+7, theoretical -> enharmonic Db)
	s1, _ := New(1, "NATURAL_MAJOR")
	pref := s1.GetPreferredSpelling("")
	if pref.RootStep != "D" || pref.RootAlter != -1 || pref.AlterSum != -5 || pref.KeySignature != -5 || pref.IsTheoretical {
		t.Fatalf("Db major pref = %+v", pref)
	}
	cs, err := s1.GetSpelling("C", intPtr(1))
	if err != nil {
		t.Fatal(err)
	}
	if cs.AlterSum != 7 || cs.KeySignature != 7 || !cs.IsTheoretical || cs.EnharmonicRoot == nil || cs.EnharmonicRoot.Step != "D" || cs.EnharmonicRoot.Alter != -1 {
		t.Fatalf("C# major = %+v", cs)
	}

	// B Lydian (key 11): isNormal sort key #0 ensures B Lydian beats Cb Lydian!
	bLyd, _ := New(11, "LYDIAN")
	bPref := bLyd.GetPreferredSpelling("")
	if bPref.RootStep != "B" || bPref.RootAlter != 0 {
		t.Fatalf("B Lydian hijacked: got %s(%d)", bPref.RootStep, bPref.RootAlter)
	}
	// Cb Major (key 11) is preserved in 21-root GetSpellings()!
	bMaj, _ := New(11, "NATURAL_MAJOR")
	hasCb := false
	for _, sp := range bMaj.GetSpellings() {
		if sp.RootStep == "C" && sp.RootAlter == -1 && sp.AlterSum == -7 {
			hasCb = true
		}
	}
	if !hasCb {
		t.Fatal("Cb Major (-7b) missing from GetSpellings() on key 11")
	}

	// G# Lydian is VALID (max |alter| = 2, isTheoretical = true, enharmonicRoot = Ab)
	lyd8, _ := New(8, "LYDIAN")
	gsLyd, err := lyd8.GetSpelling("G", intPtr(1))
	if err != nil {
		t.Fatalf("G# LYDIAN must be valid (max |alter|=2), got error: %v", err)
	}
	if !gsLyd.IsTheoretical || gsLyd.AlterSum != 9 || gsLyd.DoubleAlteredNum != 2 {
		t.Fatalf("G# LYDIAN stats = %+v", gsLyd)
	}

	// True |alter| >= 3 errors with enharmonic suggestions
	wt10, _ := New(10, "WHOLE_TONE")
	if _, err := wt10.GetSpelling("A", intPtr(1)); err == nil || !strings.Contains(err.Error(), "B♭") {
		t.Fatalf("A# WHOLE_TONE expected error suggesting B♭, got %v", err)
	}
	lyd9, _ := New(9, "LYDIAN")
	if _, err := lyd9.GetSpelling("G", intPtr(2)); err == nil || !strings.Contains(err.Error(), "A") {
		t.Fatalf("G## LYDIAN expected error suggesting A, got %v", err)
	}
}

func TestModeKeyHelpers(t *testing.T) {
	if n, err := GetModeNameByModeKey("MAJ"); err != nil || n != "自然大调" {
		t.Errorf("MAJ name = (%q, %v)", n, err)
	}
	if tp, err := GetModeTypeByModeKey("MIN"); err != nil || tp != "minor" {
		t.Errorf("MIN type = (%q, %v)", tp, err)
	}
	il, err := GetIntervalListByModeKey("NATURAL_MAJOR")
	if err != nil || len(il) != 6 || il[0].Type != "maj" || il[0].Num != 2 {
		t.Errorf("intervalList = %+v err=%v", il, err)
	}
	if _, err := GetModeNameByModeKey("XX"); err == nil {
		t.Error("XX should fail")
	}
}
