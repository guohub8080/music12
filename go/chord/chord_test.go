package chord

import (
	"reflect"
	"strings"
	"testing"
)

func mustChord(t *testing.T, root int, skel SkeletonId) *Chord {
	t.Helper()
	c, err := New(root, skel)
	if err != nil {
		t.Fatalf("New(%d, %q) error: %v", root, skel, err)
	}
	return c
}

func intPtr(v int) *int { return &v }

func TestSkeletonConstructionAndBijection(t *testing.T) {
	c := mustChord(t, 0, SkeletonMaj3)
	if c.SkeletonId() != SkeletonMaj3 || c.TriadSkeletonId() != TriadMaj3 || !c.IsSkeleton() || c.HasDecorations() {
		t.Fatalf("maj3 skeleton props: %+v", c)
	}
	if c.MatchedFormulaId() != "maj3" || c.BaseSymbol() != "" || c.ScoreSymbol() != "" || c.CnName() != "大三" {
		t.Fatalf("maj3 meta: matched=%q base=%q sym=%q cn=%q", c.MatchedFormulaId(), c.BaseSymbol(), c.ScoreSymbol(), c.CnName())
	}
	if !reflect.DeepEqual(c.PianoKeyIds(), []int{0, 4, 7}) || c.KeyMask() != 0x091 || c.NotesNum() != 3 {
		t.Fatalf("maj3 keys: ids=%v mask=%#x n=%d", c.PianoKeyIds(), c.KeyMask(), c.NotesNum())
	}
	d2pk := c.DegreeToPianoKeyId()
	if !reflect.DeepEqual(d2pk, map[int]int{1: 0, 3: 4, 5: 7}) {
		t.Fatalf("degreeToPianoKeyId = %v", d2pk)
	}

	// Non-skeleton presets must be rejected at New
	if _, err := New(0, SkeletonId("maj3b5")); err == nil || !strings.Contains(err.Error(), "18 atomic chord skeletons") {
		t.Fatalf("maj3b5 should fail at New, got: %v", err)
	}
	if _, err := New(0, SkeletonId("dom13")); err == nil || !strings.Contains(err.Error(), "18 atomic chord skeletons") {
		t.Fatalf("dom13 should fail at New, got: %v", err)
	}
	if _, err := New(12, SkeletonMaj3); err == nil || err.Error() != "rootPianoKeyId must be between 0 and 11" {
		t.Fatalf("root=12 err=%v", err)
	}
	if _, err := New(-1, SkeletonMaj3); err == nil || err.Error() != "rootPianoKeyId must be between 0 and 11" {
		t.Fatalf("root=-1 err=%v", err)
	}
}

func TestDecorationsExtAndStripping(t *testing.T) {
	// Order-independent Set
	c1 := mustChord(t, 0, SkeletonDom7)
	if _, err := c1.Set("#5", "b9"); err != nil {
		t.Fatal(err)
	}
	c2 := mustChord(t, 0, SkeletonDom7)
	if _, err := c2.Set("b9", "#5"); err != nil {
		t.Fatal(err)
	}
	if c1.MatchedFormulaId() != "dom7#5b9" || c2.MatchedFormulaId() != "dom7#5b9" || c1.ScoreSymbol() != "7#5b9" {
		t.Fatalf("dom7#5b9 mismatch: c1=(%q,%q) c2=(%q,%q)", c1.MatchedFormulaId(), c1.ScoreSymbol(), c2.MatchedFormulaId(), c2.ScoreSymbol())
	}

	// Conflicting same degree in one Set call
	if _, err := mustChord(t, 0, SkeletonDom7).Set("b9", "#9"); err == nil || !strings.Contains(err.Error(), "Conflicting") {
		t.Fatalf("expected conflicting error, got %v", err)
	}

	// Ext(13) + Set("#11") -> dom13#11 -> ToSkeleton -> dom7 -> ToTriadSkeleton -> maj3
	dom := mustChord(t, 0, SkeletonDom7)
	if _, err := dom.Ext(13); err != nil {
		t.Fatal(err)
	}
	if _, err := dom.Set("#11"); err != nil {
		t.Fatal(err)
	}
	if dom.MatchedFormulaId() != "dom13#11" || dom.ScoreSymbol() != "13#11" {
		t.Fatalf("dom13#11 got (%q, %q)", dom.MatchedFormulaId(), dom.ScoreSymbol())
	}
	sk := dom.ToSkeleton()
	if sk.SkeletonId() != SkeletonDom7 || !sk.IsSkeleton() {
		t.Fatalf("ToSkeleton got %s isSkel=%v", sk.SkeletonId(), sk.IsSkeleton())
	}
	tr := dom.ToTriadSkeleton()
	if tr.SkeletonId() != SkeletonMaj3 || !tr.IsSkeleton() {
		t.Fatalf("ToTriadSkeleton got %s isSkel=%v", tr.SkeletonId(), tr.IsSkeleton())
	}

	// Ext on triad must fail
	if _, err := mustChord(t, 0, SkeletonMaj3).Ext(9); err == nil || !strings.Contains(err.Error(), "6th or 7th skeleton") {
		t.Fatalf("expected ext triad error, got %v", err)
	}

	// Skeleton upgrade: maj3 + set(6) -> maj6
	m6 := mustChord(t, 0, SkeletonMaj3)
	if _, err := m6.Set(6); err != nil {
		t.Fatal(err)
	}
	if m6.SkeletonId() != SkeletonMaj6 || !m6.IsSkeleton() || m6.ScoreSymbol() != "6" {
		t.Fatalf("maj3.Set(6) got skel=%s isSkel=%v sym=%q", m6.SkeletonId(), m6.IsSkeleton(), m6.ScoreSymbol())
	}

	// SetOmit + Unset + ClearDecorations
	om := mustChord(t, 0, SkeletonMaj7)
	if _, err := om.SetOmit(5); err != nil {
		t.Fatal(err)
	}
	if om.ScoreSymbol() != "maj7(omit5)" || !reflect.DeepEqual(om.PianoKeyIds(), []int{0, 4, 11}) {
		t.Fatalf("maj7 omit5: sym=%q ids=%v", om.ScoreSymbol(), om.PianoKeyIds())
	}
	if _, err := om.Unset(5); err != nil {
		t.Fatal(err)
	}
	if !om.IsSkeleton() || om.ScoreSymbol() != "maj7" {
		t.Fatalf("after Unset(5): isSkel=%v sym=%q", om.IsSkeleton(), om.ScoreSymbol())
	}

	// SetSus(4) on maj7 -> maj7sus4
	ms4 := mustChord(t, 0, SkeletonMaj7)
	if _, err := ms4.SetSus(4); err != nil {
		t.Fatal(err)
	}
	if ms4.SkeletonId() != SkeletonMaj7Sus4 || ms4.ScoreSymbol() != "maj7sus4" {
		t.Fatalf("maj7.SetSus(4) got skel=%s sym=%q", ms4.SkeletonId(), ms4.ScoreSymbol())
	}

	// Chord.Find synthesizes ascending MIDI from RootPianoKeyId
	fMin := mustChord(t, 9, SkeletonMin7)
	res, err := fMin.Find(nil)
	if err != nil {
		t.Fatal(err)
	}
	foundRootPos := false
	for _, r := range res {
		if r.RootPianoKeyId == 9 && r.FormulaId == "min7" {
			if r.BassPianoKeyId != 9 || !r.IsRootPosition || r.IsInversion {
				t.Fatalf("Amin7 Find should be root position: %+v", r)
			}
			foundRootPos = true
		}
	}
	if !foundRootPos {
		t.Fatalf("Amin7 missing from Find(): %+v", res)
	}
}

func TestChordSpellingLayer3(t *testing.T) {
	// Fm -> F, Ab, C (octaveOffsets 0, 0, 1)
	fm := mustChord(t, 5, SkeletonMin3)
	sp := fm.GetPreferredSpelling("")
	if sp.RootStep != "F" || sp.RootAlter != 0 || sp.AlterSum != -1 || sp.AbsAlterSum != 1 || sp.IsTheoretical {
		t.Fatalf("Fm spelling: %+v", sp)
	}
	if len(sp.Notes) != 3 || sp.Notes[1].Step != "A" || sp.Notes[1].Alter != -1 || sp.Notes[2].Step != "C" || sp.Notes[2].OctaveOffset != 1 {
		t.Fatalf("Fm notes: %+v", sp.Notes)
	}
	notes, err := SpellingToNotes(sp, 4)
	if err != nil {
		t.Fatal(err)
	}
	if notes[0].PitchValue() != 53 || notes[1].PitchValue() != 56 || notes[2].PitchValue() != 60 {
		t.Fatalf("Fm pitchValues: %d %d %d", notes[0].PitchValue(), notes[1].PitchValue(), notes[2].PitchValue())
	}

	// Cdim7 -> C, Eb, Gb, Bbb (never hijacked by B#dim7!)
	cdim7 := mustChord(t, 0, SkeletonDim7)
	spDim := cdim7.GetPreferredSpelling("")
	if spDim.RootStep != "C" || spDim.RootAlter != 0 || spDim.Notes[3].Step != "B" || spDim.Notes[3].Alter != -2 {
		t.Fatalf("Cdim7 spelling: %+v", spDim)
	}

	// Fb dim7 -> |alter| >= 3 error suggesting E
	fbDim := mustChord(t, 4, SkeletonDim7)
	if _, err := fbDim.GetSpelling("F", intPtr(-1)); err == nil || !strings.Contains(err.Error(), "E") {
		t.Fatalf("Fb dim7 expected error suggesting E, got: %v", err)
	}

	// Gb dim7 -> theoretical with enharmonicRoot F#
	fsDim := mustChord(t, 6, SkeletonDim7)
	spGb, err := fsDim.GetSpelling("G", intPtr(-1))
	if err != nil {
		t.Fatal(err)
	}
	if !spGb.IsTheoretical || spGb.EnharmonicRoot == nil || spGb.EnharmonicRoot.Step != "F" || spGb.EnharmonicRoot.Alter != 1 {
		t.Fatalf("Gb dim7 spelling: %+v", spGb)
	}
}

func TestParseChordSymbolAndFromSymbol(t *testing.T) {
	p, err := ParseChordSymbol("C7(b9,#11,omit5)")
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != KindChord || p.SkeletonId == nil || *p.SkeletonId != SkeletonDom7 || p.FormulaId != nil {
		t.Fatalf("parsed C7(b9,#11,omit5): %+v", p)
	}
	c, err := ParsedChordToChord(p)
	if err != nil || c == nil {
		t.Fatalf("ParsedChordToChord: c=%v err=%v", c, err)
	}
	if c.SkeletonId() != SkeletonDom7 || !reflect.DeepEqual(c.PianoKeyIds(), []int{0, 4, 10, 1, 6}) {
		t.Fatalf("restored chord: skel=%s ids=%v", c.SkeletonId(), c.PianoKeyIds())
	}

	// Harte dialect with degree bass
	ph, err := ParseChordSymbol("G:maj(6)/5")
	if err != nil {
		t.Fatal(err)
	}
	if ph.Dialect != "harte" || ph.SkeletonId == nil || *ph.SkeletonId != SkeletonMaj6 || ph.BassPianoKeyId == nil || *ph.BassPianoKeyId != 2 {
		t.Fatalf("G:maj(6)/5: %+v", ph)
	}

	// Power chord, N.C., X
	pp, err := ParseChordSymbol("Bb5")
	if err != nil || pp.Kind != KindPower || *pp.RootPianoKeyId != 10 {
		t.Fatalf("Bb5: %+v err=%v", pp, err)
	}
	if _, err := FromSymbol("Bb5"); err == nil {
		t.Fatal("FromSymbol(Bb5) should fail")
	}
	if _, err := ParseChordSymbol("C7alt"); err == nil || !strings.Contains(err.Error(), "alt") {
		t.Fatalf("C7alt expected alt error, got %v", err)
	}
}
