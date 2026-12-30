package find

import (
	"reflect"
	"strings"
	"testing"

	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/data"
)

func reading(t *testing.T, midi []int, cfg *FindConfig) []FindResult {
	t.Helper()
	rs, err := FindChord(midi, cfg)
	if err != nil {
		t.Fatalf("FindChord(%v) error: %v", midi, err)
	}
	return rs
}

type vec struct {
	id   string
	root int
	bass int
	rp   bool
	ex   bool
	tier int
	tr   []data.TransformKV
	nm   string
	cf   bool
}

func expect(t *testing.T, rs []FindResult, want []vec) {
	t.Helper()
	if len(rs) != len(want) {
		t.Fatalf("got %d readings, want %d: %+v", len(rs), len(want), rs)
	}
	for i, w := range want {
		g := rs[i]
		if g.FormulaId != w.id || g.RootPianoKeyId != w.root || g.BassPianoKeyId != w.bass ||
			g.IsRootPosition != w.rp || g.IsInversion != !w.rp ||
			g.IsExact != w.ex || g.Tier != w.tier || g.ChordName != w.nm || g.IsChordFormula != w.cf {
			t.Fatalf("case %d: got %+v, want %+v", i, g, w)
		}
		if !reflect.DeepEqual(g.Transform, w.tr) {
			t.Fatalf("case %d transform: got %+v want %+v", i, g.Transform, w.tr)
		}
	}
}

func TestFindBasicVectors(t *testing.T) {
	omit5 := []data.TransformKV{{Key: "omit", Value: []int{5}}}
	expect(t, reading(t, []int{60, 64, 67}, nil), []vec{
		{"maj3", 0, 0, true, true, 1, nil, "Cmaj3", true},
		{"sus4add6", 7, 0, false, false, 2, omit5, "Gsus4add6", true},
	})
	expect(t, reading(t, []int{64, 67, 72}, nil), []vec{
		{"maj3", 0, 4, false, true, 1, nil, "Cmaj3", true},
		{"sus4add6", 7, 4, false, false, 2, omit5, "Gsus4add6", true},
	})
	expect(t, reading(t, []int{60, 64, 67, 69}, nil), []vec{
		{"maj6", 0, 0, true, true, 1, nil, "Cmaj6", true},
		{"min7", 9, 0, false, true, 1, nil, "Amin7", true},
	})
	expect(t, reading(t, []int{60, 64, 71}, nil), []vec{
		{"spset-phrygian_sus", 11, 0, false, true, 1, nil, "B·Phrygian挂留前三音", false},
		{"maj7", 0, 0, true, false, 2, omit5, "Cmaj7", true},
	})
	expect(t, reading(t, []int{60, 63, 64}, nil), []vec{
		{"spset-split_third", 0, 0, true, true, 1, nil, "C·分叉三和弦", false},
	})
	expect(t, reading(t, []int{60, 63, 66, 69}, nil), []vec{
		{"dim7", 0, 0, true, true, 1, nil, "Cdim7", true},
		{"dim7", 3, 0, false, true, 1, nil, "Qdim7", true},
		{"dim7", 6, 0, false, true, 1, nil, "Xdim7", true},
		{"dim7", 9, 0, false, true, 1, nil, "Adim7", true},
	})
	// Negative MIDI root position & inversion
	neg := reading(t, []int{-1, 3, 6}, nil)
	if neg[0].RootPianoKeyId != 11 || neg[0].BassPianoKeyId != 11 || !neg[0].IsRootPosition || neg[0].FormulaId != "maj3" {
		t.Fatalf("neg root pos: %+v", neg[0])
	}
	negInv := reading(t, []int{-4, -1, 4}, nil)
	if negInv[0].RootPianoKeyId != 4 || negInv[0].BassPianoKeyId != 8 || negInv[0].IsRootPosition || !negInv[0].IsInversion {
		t.Fatalf("neg inv: %+v", negInv[0])
	}
}

func TestFindConfigFilters(t *testing.T) {
	rs := reading(t, []int{60, 64, 67, 69}, &FindConfig{OnlyRootPosition: true})
	if len(rs) != 1 || rs[0].FormulaId != "maj6" || !rs[0].IsRootPosition {
		t.Fatalf("onlyRootPosition: %+v", rs)
	}
	rs = reading(t, []int{60, 64, 67, 69}, &FindConfig{RootPianoKeyId: IntPtr(9)})
	if len(rs) != 1 || rs[0].FormulaId != "min7" || rs[0].RootPianoKeyId != 9 || rs[0].BassPianoKeyId != 0 || rs[0].IsRootPosition || !rs[0].IsInversion {
		t.Fatalf("root9: %+v", rs)
	}
	if _, err := FindChord([]int{60, 64, 67}, &FindConfig{RootPianoKeyId: IntPtr(12)}); err == nil || !strings.Contains(err.Error(), "between 0 and 11") {
		t.Fatalf("invalid rootPianoKeyId err: %v", err)
	}
}

func TestFindEdgeCases(t *testing.T) {
	if _, err := FindChord([]int{60, 64}, nil); err == nil || err.Error() != "Input must contain at least 3 notes." {
		t.Fatalf("2 notes: %v", err)
	}
	if _, err := FindChord([]int{60, 60, 72}, nil); err == nil || err.Error() != "Input must contain at least 3 unique notes." {
		t.Fatalf("dup: %v", err)
	}
	// 3 distinct MIDI values folding to only 2 pitch classes (C4, E4, C5 -> [0, 4])
	if _, err := FindChord([]int{60, 64, 72}, nil); err == nil || err.Error() != "Input must contain at least 3 unique notes." {
		t.Fatalf("octave dup 2 pcs: %v", err)
	}
	if rs, _ := FindChord([]int{0, 1, 2, 3, 4, 5, 6, 7}, nil); len(rs) != 0 {
		t.Fatalf("8 keys: %+v", rs)
	}
	rs, err := FindChord([]int{0, 1, 2, 3, 4, 5, 6, 7}, &FindConfig{Fallback: "pcset"})
	if err != nil || len(rs) != 1 || rs[0].Type != "pcset" || rs[0].Pcset == nil {
		t.Fatalf("fallback: %v %+v", err, rs)
	}
}

func TestRestoreAndBass(t *testing.T) {
	f2 := reading(t, []int{60, 64, 71}, nil)
	rc, err := RestoreChord(f2[1].Entry)
	if err != nil || rc == nil {
		t.Fatalf("restoreChord: %v %+v", err, rc)
	}
	if !reflect.DeepEqual(rc.PianoKeyIds(), []int{0, 4, 11}) || rc.ScoreSymbol() != "maj7(omit5)" {
		t.Fatalf("restoreChord: ids=%v sym=%q", rc.PianoKeyIds(), rc.ScoreSymbol())
	}

	b, err := GetBassPianoKeyId([]int{-1, 3, 6})
	if err != nil || b != 11 {
		t.Fatalf("neg bass: %d %v", b, err)
	}
	maj3 := FindByHash([]int{0, 4, 7})[0]
	s, err := SlashDisplay(maj3.Entry, []int{64, 67, 72}, "")
	if err != nil || s != "C/E" {
		t.Fatalf("slash: %q err=%v", s, err)
	}
}

func TestScaleHashAndLazySpellings(t *testing.T) {
	ids := []int{0, 2, 4, 5, 7, 9, 11}
	rs, err := FindByScaleHash(ids, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"C·自然大调", "F·Lydian", "G·Mixolydian", "A·自然小调", "D·Dorian", "E·Phrygian", "B·Locrian"}
	got := make([]string, len(rs))
	for i, r := range rs {
		got[i] = r.ScaleName
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SH: %v", got)
	}
	// Check lazy Spellings on Db/C# major keyset
	dbRes, err := FindByScaleHash([]int{0, 1, 3, 5, 6, 8, 10}, nil)
	if err != nil || len(dbRes) == 0 {
		t.Fatalf("Db keyset: %v %v", dbRes, err)
	}
	spellings, err := dbRes[0].Spellings()
	if err != nil || len(spellings) != 2 || spellings[0].RootStep != "D" || spellings[0].AlterSum != -5 || spellings[1].RootStep != "C" || spellings[1].AlterSum != 7 {
		t.Fatalf("Db spellings: %+v err=%v", spellings, err)
	}
	// Scope filtering
	majOnly, err := FindByScaleHash(ids, &ScaleHashOptions{Scope: ScopeMajor})
	if err != nil || len(majOnly) != 1 || majOnly[0].ScaleModeId != "NATURAL_MAJOR" {
		t.Fatalf("SH ScopeMajor: %+v err=%v", majOnly, err)
	}
}

func TestFormatSimplifyDegreeZeroGlue(t *testing.T) {
	// Direct passthrough of *chord.Chord
	c, _ := chord.New(0, chord.SkeletonMaj7)
	_, _ = c.Set("#11")
	if sym, err := FormatChordSymbol(c, &FormatChordOptions{QualityStyle: QualityJazz}); err != nil || sym != "CΔ7#11" {
		t.Fatalf("Chord -> FormatChordSymbol: %q err=%v", sym, err)
	}

	// Direct passthrough of ParsedChordSymbol including sentinels
	nc, _ := chord.ParseChordSymbol("N.C.")
	if sym, err := FormatChordSymbol(nc, nil); err != nil || sym != "N.C." {
		t.Fatalf("N.C. format: %q err=%v", sym, err)
	}
	if deg, err := FormatChordDegree(nc, KeyContext{TonicPianoKeyId: 0, Mode: "major"}, nil); err != nil || deg != "N.C." {
		t.Fatalf("N.C. degree: %q err=%v", deg, err)
	}
	if _, err := SimplifyChord(nc, 1); err == nil {
		t.Fatal("SimplifyChord(N.C.) should fail")
	}

	// Direct passthrough of FindChord result
	found := reading(t, []int{64, 67, 72}, nil)[0]
	if sym, err := FormatChordSymbol(found, nil); err != nil || sym != "C/E" {
		t.Fatalf("FindResult -> FormatChordSymbol: %q err=%v", sym, err)
	}
	if deg, err := FormatChordDegree(found, KeyContext{TonicPianoKeyId: 0, Mode: "major"}, nil); err != nil || deg != "I/3" {
		t.Fatalf("FindResult -> FormatChordDegree: %q err=%v", deg, err)
	}

	// Direct passthrough of SimplifiedChord
	simp, err := SimplifyChord(FormatChordInput{RootPianoKeyId: 0, FormulaId: "maj13#11", BassPianoKeyId: IntPtr(4)}, 2)
	if err != nil || simp.FormulaId != "maj7" || simp.BassPianoKeyId != nil {
		t.Fatalf("SimplifyChord L2: %+v err=%v", simp, err)
	}
	if sym, err := FormatChordSymbol(simp, nil); err != nil || sym != "Cmaj7" {
		t.Fatalf("SimplifiedChord -> FormatChordSymbol: %q err=%v", sym, err)
	}

	// Direct passthrough of ChromaChordCandidate
	cands, err := FindChordWeighted([]WeightedMidiNote{{Midi: 60}, {Midi: 67}}, &ChromaScoreConfig{TopK: IntPtr(1)})
	if err != nil || len(cands) != 1 || cands[0].FormulaId != "power5" {
		t.Fatalf("FindChordWeighted power5: %+v err=%v", cands, err)
	}
	if sym, err := FormatChordSymbol(cands[0], nil); err != nil || sym != "C5" {
		t.Fatalf("ChromaChordCandidate -> FormatChordSymbol: %q err=%v", sym, err)
	}
}
