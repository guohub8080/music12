package factory

import (
	"reflect"
	"testing"

	"github.com/guohub8080/music12/go/v6/chord"
)

func TestGetNote(t *testing.T) {
	n, err := GetNote("c", 0, 4)
	if err != nil {
		t.Fatal(err)
	}
	if n.Step() != "C" || n.Octave != 4 {
		t.Errorf("step/octave: %s %d", n.Step(), n.Octave)
	}
	d, _ := GetNoteDefaultOctave("D", -1)
	if d.Octave != 5 {
		t.Errorf("default octave should be 5, got %d", d.Octave)
	}
	if _, err := GetNote("H", 0, 4); err == nil || err.Error() != "Invalid step." {
		t.Errorf("H: %v", err)
	}
	if _, err := GetNote("C", 3, 4); err == nil || err.Error() != "Invalid alter." {
		t.Errorf("alter 3: %v", err)
	}
}

func TestGetInterval(t *testing.T) {
	i, err := GetInterval(" maj ", 3)
	if err != nil {
		t.Fatal(err)
	}
	if i.SemitoneGap != 4 {
		t.Errorf("semitoneGap: %d", i.SemitoneGap)
	}
}

func TestGetChord(t *testing.T) {
	c, err := GetChord("C", 0, chord.SkeletonMaj7)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Set("#11"); err != nil {
		t.Fatal(err)
	}
	if c.SkeletonId() != chord.SkeletonMaj7 || c.MatchedFormulaId() != "maj7#11" || c.ScoreSymbol() != "maj7#11" {
		t.Fatalf("getChord+set: skel=%s matched=%s sym=%s", c.SkeletonId(), c.MatchedFormulaId(), c.ScoreSymbol())
	}
	if !reflect.DeepEqual(c.PianoKeyIds(), []int{0, 4, 7, 11, 6}) {
		t.Errorf("ids: %v", c.PianoKeyIds())
	}
	if _, err := GetChord("H", 0, chord.SkeletonMaj7); err == nil {
		t.Error("H should fail at note step")
	}
	if _, err := GetChord("C", 0, chord.SkeletonId("dom13")); err == nil {
		t.Error("non-skeleton dom13 should fail")
	}
}

func TestGetScale(t *testing.T) {
	s, err := GetScale("C", 0, " natural_major ")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.PianoKeyIds(), []int{0, 2, 4, 5, 7, 9, 11}) {
		t.Fatalf("ids: %v", s.PianoKeyIds())
	}
	sp, err := s.GetSpelling("C", nil)
	if err != nil || sp.AlterSum != 0 {
		t.Errorf("C major alterSum: %+v err=%v", sp, err)
	}
	ion, err := GetScale("C", 0, "IONIAN")
	if err != nil || ion.ScaleModeId() != "NATURAL_MAJOR" || ion.ProfileId() != "IONIAN" {
		t.Fatalf("IONIAN: %+v err=%v", ion, err)
	}
	sm, err := GetScale("C", 0, "NATURAL_MINOR")
	if err != nil {
		t.Fatal(err)
	}
	spMin, err := sm.GetSpelling("C", nil)
	if err != nil || spMin.AlterSum != -3 {
		t.Errorf("C minor alterSum: %+v err=%v", spMin, err)
	}
	if _, err := GetScale("Z", 0, "NATURAL_MAJOR"); err == nil {
		t.Error("Z should fail")
	}
}
