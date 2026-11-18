package note

import (
	"errors"
	"testing"
)

func mustNote(t *testing.T, step string, alter, octave int) *Note {
	t.Helper()
	n, err := NewNote(step, alter, octave)
	if err != nil {
		t.Fatalf("NewNote(%q,%d,%d): %v", step, alter, octave, err)
	}
	return n
}

// 基准值来自 static-data/notes.json 实测行（spec/01 §3）。
func TestNoteBasics(t *testing.T) {
	c4 := mustNote(t, "C", 0, 4)
	if c4.PitchValue() != 48 || c4.PianoKeyId() != 0 || c4.ArtName() != "C" {
		t.Fatalf("C4: pv=%d id=%d art=%q", c4.PitchValue(), c4.PianoKeyId(), c4.ArtName())
	}
	if c4.SimpleDescription() != "C4" || c4.FifthValue() != 0 || !c4.IsNormal() || c4.IsBlack() {
		t.Fatalf("C4 flags: isNormal=%v isBlack=%v", c4.IsNormal(), c4.IsBlack())
	}
	cs4 := mustNote(t, "C", 1, 4)
	if cs4.PitchValue() != 49 || cs4.PianoKeyId() != 1 || !cs4.IsBlack() || cs4.FifthValue() != 7 || cs4.ArtName() != "C♯" {
		t.Fatalf("C♯4: %+v pv=%d", cs4.Meta, cs4.PitchValue())
	}
	eb4 := mustNote(t, "E", -1, 4)
	if eb4.PitchValue() != 51 || eb4.PianoKeyId() != 3 || eb4.PianoKeySymbol() != "Q" || eb4.ArtName() != "E♭" {
		t.Fatalf("E♭4: %+v pv=%d", eb4.Meta, eb4.PitchValue())
	}
}

// pitchValue 正向非单射：C♭4(4,-1)≡B3(3,11)≡47；B♯3(3,12)≡C4(4,0)≡48。
func TestPitchValueCollisions(t *testing.T) {
	cb4 := mustNote(t, "C", -1, 4)
	b3 := mustNote(t, "B", 0, 3)
	if cb4.PitchValue() != 47 || b3.PitchValue() != 47 {
		t.Fatalf("C♭4=%d B3=%d, want both 47", cb4.PitchValue(), b3.PitchValue())
	}
	if cb4.PianoKeyId() != 11 || cb4.IsNormal() {
		t.Fatalf("C♭4: id=%d isNormal=%v, want 11/false", cb4.PianoKeyId(), cb4.IsNormal())
	}
	bs3 := mustNote(t, "B", 1, 3)
	if bs3.PitchValue() != 48 || bs3.PianoKeyId() != 0 || bs3.Semitone() != 12 {
		t.Fatalf("B♯3: pv=%d id=%d semitone=%d", bs3.PitchValue(), bs3.PianoKeyId(), bs3.Semitone())
	}
}

func TestDoubleAlters(t *testing.T) {
	fss4 := mustNote(t, "F", 2, 4)
	if fss4.Semitone() != 7 || fss4.PianoKeyId() != 7 || fss4.ArtName() != "F♯♯" || fss4.MathName() != "F+2" || fss4.PianoKeySymbol() != "G" {
		t.Fatalf("F♯♯4: %+v", fss4.Meta)
	}
	dbb4 := mustNote(t, "D", -2, 4)
	if dbb4.PitchValue() != 48 || dbb4.FifthValue() != -12 || dbb4.PianoKeyId() != 0 {
		t.Fatalf("D♭♭4: %+v pv=%d", dbb4.Meta, dbb4.PitchValue())
	}
}

func TestInvalidNote(t *testing.T) {
	for _, c := range [][3]any{{"H", 0, 4}, {"C", 3, 4}, {"c", 0, 4}, {"C", -3, 4}} {
		if _, err := NewNote(c[0].(string), c[1].(int), c[2].(int)); !errors.Is(err, ErrInvalidNote) {
			t.Fatalf("NewNote(%v,%v,%v) err=%v, want ErrInvalidNote", c[0], c[1], c[2], err)
		}
	}
}
