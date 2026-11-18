package factory

import "testing"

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
	c, err := GetChord("C", 0, "maj7")
	if err != nil {
		t.Fatal(err)
	}
	ids, err := c.PianoKeyIds()
	if err != nil {
		t.Fatal(err)
	}
	want := []int{0, 4, 7, 11}
	if len(ids) != len(want) {
		t.Fatalf("ids: %v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("ids[%d]: %d", i, ids[i])
		}
	}
	if _, err := GetChord("H", 0, "maj7"); err == nil {
		t.Error("H should fail at note step")
	}
}

func TestGetScale(t *testing.T) {
	s, err := GetScale("C", 0, " natural_major ")
	if err != nil {
		t.Fatal(err)
	}
	ids := s.PianoKeyIds()
	want := []int{0, 2, 4, 5, 7, 9, 11}
	if len(ids) != len(want) {
		t.Fatalf("ids: %v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("ids[%d]: %d", i, ids[i])
		}
	}
	sum, _ := s.GetAlterSum("C")
	if sum != 0 {
		t.Errorf("alterSum: %d", sum)
	}
	sm, _ := GetScale("C", 0, "NATURAL_MINOR")
	sumM, _ := sm.GetAlterSum("C")
	if sumM != -3 {
		t.Errorf("minor alterSum: %d", sumM)
	}
	if _, err := GetScale("Z", 0, "NATURAL_MAJOR"); err == nil {
		t.Error("Z should fail")
	}
}
