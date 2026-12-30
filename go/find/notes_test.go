package find

import (
	"strings"
	"testing"
)

func TestFindNotesInChordsV6(t *testing.T) {
	// Single note "C" excludes root 0 by default
	res, err := FindNotesInChords("C", nil)
	if err != nil || len(res) == 0 {
		t.Fatalf("FindNotesInChords(C): len=%d err=%v", len(res), err)
	}
	for _, r := range res {
		if r.RootPianoKeyId == 0 {
			t.Fatalf("single note C must exclude root 0, got %+v", r)
		}
	}
	// Multi-note ["C", "E"] includes root 0 by default
	ce, err := FindNotesInChords([]string{"C", "E"}, &FindNotesInChordsOptions{FormulaIds: []string{"maj3", "min3"}})
	if err != nil {
		t.Fatal(err)
	}
	foundCmaj := false
	foundAmin := false
	for _, r := range ce {
		if r.ChordName == "Cmaj3" {
			foundCmaj = true
		}
		if r.ChordName == "Amin3" {
			foundAmin = true
			if r.MatchedNotes[0].IntervalNum != 3 || r.MatchedNotes[0].IntervalType != "min" || r.MatchedNotes[1].IntervalNum != 5 {
				t.Fatalf("Amin3 matchedNotes = %+v", r.MatchedNotes)
			}
			// Lazy Chord() works
			c, cErr := r.Chord()
			if cErr != nil || c == nil || c.RootPianoKeyId != 9 {
				t.Fatalf("lazy Chord() = (%v, %v)", c, cErr)
			}
		}
	}
	if !foundCmaj || !foundAmin {
		t.Fatalf("expected Cmaj3 and Amin3 in %+v", ce)
	}

	// Rejects ambiguous accidental names like "C#"
	if _, err := FindNotesInChords("C#", nil); err == nil || !strings.Contains(err.Error(), "Invalid note symbol") {
		t.Fatalf("expected Invalid note symbol error, got %v", err)
	}
}

func TestFindNotesInScalesV6(t *testing.T) {
	// Default scope "majorMinor", single note "C" excludes root 0 -> 12 results
	res, err := FindNotesInScales("C", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 12 {
		t.Fatalf("FindNotesInScales(C) default majorMinor len = %d, want 12", len(res))
	}
	for _, r := range res {
		if r.RootPianoKeyId == 0 {
			t.Fatalf("single note C must exclude root 0, got %+v", r)
		}
	}
	// Profile ID override: YA_YUE_YU -> canonical DORIAN, activeProfileId YA_YUE_YU
	yyu, err := FindNotesInScales([]string{"C", "D"}, &FindNotesInScalesOptions{
		ScaleModeIds: []string{"YA_YUE_YU"},
		ExcludeRoots: []any{"C"},
	})
	if err != nil || len(yyu) == 0 {
		t.Fatalf("YA_YUE_YU: %v %v", yyu, err)
	}
	if yyu[0].ScaleModeId != "DORIAN" || yyu[0].ActiveProfileId != "YA_YUE_YU" || yyu[0].CnName != "雅乐羽调式" {
		t.Fatalf("YA_YUE_YU result = %+v", yyu[0])
	}
	sc, err := yyu[0].Scale()
	if err != nil || sc.ProfileId() != "YA_YUE_YU" {
		t.Fatalf("lazy Scale() = (%v, %v)", sc, err)
	}

	// Union of scopes ["majorMinor", "pentatonic"]
	unionRes, err := FindNotesInScales([]string{"C", "E"}, &FindNotesInScalesOptions{
		Scopes: []ScaleScope{ScopeMajorMinor, ScopePentatonic},
	})
	if err != nil || len(unionRes) == 0 {
		t.Fatalf("union scopes: %v %v", unionRes, err)
	}
}

func TestFindScaleByDegreePositionsV6(t *testing.T) {
	r, err := FindScaleByDegreePositions([]DegreePositionConstraint{
		{PianoKeyId: 0, As: 1},
		{PianoKeyId: 4, As: 3},
	})
	if err != nil || len(r) == 0 {
		t.Fatalf("no matches: %v", err)
	}
	has := func(mode string) bool {
		for _, x := range r {
			if x.ScaleModeId == mode && x.RootPianoKeyId == 0 {
				return true
			}
		}
		return false
	}
	if !has("NATURAL_MAJOR") || !has("LYDIAN") {
		t.Error("C major / Lydian expected")
	}
	rMaj, err := FindScaleByDegreePositions([]DegreePositionConstraint{
		{PianoKeyId: 0, As: 1},
		{PianoKeyId: 4, As: 10},
	}, &FindScaleByDegreePositionsOptions{Scope: ScopeMajor})
	if err != nil || len(rMaj) != 1 || rMaj[0].ScaleModeId != "NATURAL_MAJOR" {
		t.Fatalf("ScopeMajor compound degree 10: %+v err=%v", rMaj, err)
	}
}
