package find

import (
	"reflect"
	"testing"

	"github.com/guohub8080/music12/go/v5/data"
)

func ip(i int) *int { return &i }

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
		if g.Entry.FormulaId != w.id || g.Entry.PianoKeyIdRoot != w.root ||
			g.IsExact != w.ex || g.Entry.Tier != w.tier || g.ChordName != w.nm || g.Entry.IsChordFormula != w.cf {
			t.Fatalf("case %d: got %+v, want %+v", i, g.Entry, w)
		}
		if !reflect.DeepEqual(g.Entry.Transform, w.tr) {
			t.Fatalf("case %d transform: got %+v want %+v", i, g.Entry.Transform, w.tr)
		}
	}
}

func TestFindBasicVectors(t *testing.T) {
	omit5 := []data.TransformKV{{Key: "omit", Value: []int{5}}}
	expect(t, reading(t, []int{60, 64, 67}, nil), []vec{
		{"maj3", 0, true, 1, nil, "Cmaj3", true},
		{"6sus4", 7, false, 2, omit5, "G6sus4", true},
	})
	expect(t, reading(t, []int{60, 64, 67, 69}, nil), []vec{
		{"maj3add6", 0, true, 1, nil, "Cmaj3add6", true},
		{"min7", 9, true, 1, nil, "Amin7", true},
	})
	expect(t, reading(t, []int{60, 64, 71}, nil), []vec{
		{"spset-phrygian_sus", 11, true, 1, nil, "B·Phrygian挂留前三音", false},
		{"maj7", 0, false, 2, omit5, "Cmaj7", true},
	})
	expect(t, reading(t, []int{60, 63, 64}, nil), []vec{
		{"spset-split_third", 0, true, 1, nil, "C·分叉三和弦", false},
	})
	expect(t, reading(t, []int{60, 63, 66, 69}, nil), []vec{
		{"dim7", 0, true, 1, nil, "Cdim7", true},
		{"dim7", 3, true, 1, nil, "Qdim7", true},
		{"dim7", 6, true, 1, nil, "Xdim7", true},
		{"dim7", 9, true, 1, nil, "Adim7", true},
	})
	expect(t, reading(t, []int{60, 62, 67, 69, 71}, nil), []vec{
		{"maj13sus2", 0, true, 1, nil, "Cmaj13sus2", true},
		{"min11", 9, false, 2, omit5, "Amin11", true},
	})
}

func TestFindConfigFilters(t *testing.T) {
	rs := reading(t, []int{60, 64, 67, 69}, &FindConfig{RootNoteLocation: ip(0)})
	if rs[0].Entry.FormulaId != "maj3add6" || !rs[0].IsRootPosition {
		t.Fatalf("root0: %+v", rs[0])
	}
	rs = reading(t, []int{60, 64, 67, 69}, &FindConfig{RootNoteLocation: ip(9)})
	if rs[0].Entry.FormulaId != "min7" || rs[0].Entry.PianoKeyIdRoot != 9 {
		t.Fatalf("root9: %+v", rs[0])
	}
	rs = reading(t, []int{60, 64, 67, 69}, &FindConfig{IsStrict: true})
	if len(rs) != 2 || !rs[0].IsExact || !rs[1].IsExact {
		t.Fatalf("strict: %+v", rs)
	}
	rs = reading(t, []int{60, 64, 71}, &FindConfig{IsStrict: true})
	if len(rs) != 1 || rs[0].Entry.FormulaId != "spset-phrygian_sus" {
		t.Fatalf("strict set: %+v", rs)
	}
}

func TestFindEdgeCases(t *testing.T) {
	if _, err := FindChord([]int{60, 64}, nil); err == nil || err.Error() != "Input must contain at least 3 notes." {
		t.Fatalf("2 notes: %v", err)
	}
	if _, err := FindChord([]int{60, 60, 72}, nil); err == nil || err.Error() != "Input must contain at least 3 unique notes." {
		t.Fatalf("dup: %v", err)
	}
	// 8 个不同键 → 空
	if rs, _ := FindChord([]int{0, 1, 2, 3, 4, 5, 6, 7}, nil); len(rs) != 0 {
		t.Fatalf("8 keys: %+v", rs)
	}
	// fallback
	rs, err := FindChord([]int{0, 1, 2, 3, 4, 5, 6, 7}, &FindConfig{Fallback: "pcset"})
	if err != nil || len(rs) != 1 || rs[0].Type != "pcset" || rs[0].Pcset == nil {
		t.Fatalf("fallback: %v %+v", err, rs)
	}
	// 同 midi 不同八度折叠成同一键集（8 音 midi → 6 键 → 全音六音）
	rs = reading(t, []int{60, 62, 64, 66, 68, 70, 72, 74}, nil)
	if len(rs) != 1 || rs[0].Entry.FormulaId != "spset-whole_tone" || rs[0].ChordName != "C·全音六音" {
		t.Fatalf("octave fold: %+v", rs)
	}
	// [0,4,7,10] 桶：set 德国增六在前，dom7 在后
	rs = reading(t, []int{60, 64, 67, 70}, nil)
	if rs[0].Entry.IsChordFormula || rs[0].ChordName != "E·德国增六" {
		t.Fatalf("ger6 first: %+v", rs[0])
	}
	if rs[1].Entry.FormulaId != "dom7" || !rs[1].IsExact {
		t.Fatalf("dom7 second: %+v", rs[1])
	}
}

func TestRestore(t *testing.T) {
	e0 := FindByHash([]int{0, 3, 4})[0]
	se := RestoreSet(e0)
	if se == nil || se.SetId != "spset-split_third" || se.CnName != "分叉三和弦" || se.Forte != "3-3A" {
		t.Fatalf("restoreSet: %+v", se)
	}
	if !reflect.DeepEqual(se.PianoKeyIds, []int{0, 3, 4}) {
		t.Fatalf("restoreSet ids: %v", se.PianoKeyIds)
	}
	c0 := FindByHash([]int{0, 4, 7})[0]
	if !reflect.DeepEqual(RestoreChordIds(c0), []int{0, 4, 7}) {
		t.Fatalf("restoreChordIds: %v", RestoreChordIds(c0))
	}
	if got := RenderTransform(omit5kv()); got != "omit5" {
		t.Fatalf("renderTransform: %q", got)
	}
	// 完整 Chord 还原：maj7(omit5) → M7(omit5)，键集 [0,4,11]
	f2 := reading(t, []int{60, 64, 71}, nil)
	rc, err := RestoreChord(f2[1].Entry)
	if err != nil || rc == nil {
		t.Fatalf("restoreChord: %v %+v", err, rc)
	}
	if ids, _ := rc.PianoKeyIds(); !reflect.DeepEqual(ids, []int{0, 4, 11}) {
		t.Fatalf("restoreChord ids: %v", ids)
	}
	if sym := rc.ScoreSymbol(); sym != "M7(omit5)" {
		t.Fatalf("restoreChord sym: %q", sym)
	}
}

func omit5kv() []data.TransformKV {
	return []data.TransformKV{{Key: "omit", Value: []int{5}}}
}

func TestBass(t *testing.T) {
	b, err := GetBassPianoKeyId([]int{64, 67, 72})
	if err != nil || b != 4 {
		t.Fatalf("bass: %d %v", b, err)
	}
	if _, err := GetBassPianoKeyId(nil); err == nil || err.Error() != "Input must be a non-empty array." {
		t.Fatalf("bass empty: %v", err)
	}
	maj3 := FindByHash([]int{0, 4, 7})[0]
	inv, _ := IsInversion(maj3, []int{64, 67, 72})
	if !inv {
		t.Fatal("isInversion should be true")
	}
	inv, _ = IsInversion(maj3, []int{60, 64, 67})
	if inv {
		t.Fatal("isInversion should be false")
	}
	s, _ := SlashDisplay(maj3, []int{64, 67, 72}, "")
	if s != "C/E" {
		t.Fatalf("slash: %q", s)
	}
	dom7 := FindByHash([]int{0, 4, 7, 10})
	var dom7e data.HashEntry
	for _, e := range dom7 {
		if e.IsChordFormula {
			dom7e = e
		}
	}
	s, _ = SlashDisplay(dom7e, []int{64, 67, 72, 76}, "")
	if s != "C7/E" {
		t.Fatalf("slash dom7: %q", s)
	}
}

func TestPcset(t *testing.T) {
	p := FindPcset([]int{0, 1, 4})
	if !reflect.DeepEqual(p.PrimeFormIds, []int{0, 1, 4}) || p.Forte != "3-3" || p.CnName != "半音叠大三组" {
		t.Fatalf("p14: %+v", p)
	}
	if p.NearestDistance != 1 || len(p.Nearests) < 3 {
		t.Fatalf("p14 nearests: %+v", p.Nearests)
	}
	if p.Nearests[0].FormulaId != "minmaj7" || p.Nearests[0].TransformString != "omit5" || p.Nearests[0].MaskDistance != 1 {
		t.Fatalf("p14 n0: %+v", p.Nearests[0])
	}
	wt := FindPcset([]int{0, 2, 4, 6, 8, 10})
	if wt.NearestDistance != 1 || len(wt.Nearests) != 12 {
		t.Fatalf("wt: dist=%d n=%d", wt.NearestDistance, len(wt.Nearests))
	}
	if wt.Nearests[0].FormulaId != "dom9#5" || wt.Nearests[0].Root != 0 || wt.Nearests[0].TransformString != "extraX" {
		t.Fatalf("wt n0: %+v", wt.Nearests[0])
	}
	if wt.Forte != "" {
		t.Fatalf("wt forte should be empty: %q", wt.Forte)
	}
}

func TestScaleHash(t *testing.T) {
	ids := []int{0, 2, 4, 5, 7, 9, 11}
	rs := FindByScaleHash(ids, nil)
	want := []string{"C·自然大调", "F·Lydian", "G·Mixolydian", "A·自然小调", "D·Dorian", "E·Phrygian", "B·Locrian"}
	got := make([]string, len(rs))
	for i, r := range rs {
		got[i] = r.ScaleName
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SH: %v", got)
	}
	one := FindByScaleHash(ids, &ScaleHashOptions{ScaleModeIds: []string{"DORIAN"}})
	if len(one) != 1 || one[0].ScaleName != "D·Dorian" {
		t.Fatalf("SH opt: %+v", one)
	}
	excl := FindByScaleHash(ids, &ScaleHashOptions{ExcludeAsRoot: ip(0)})
	if len(excl) != 6 || excl[0].ScaleName != "F·Lydian" {
		t.Fatalf("SH excl: %+v", excl)
	}
	sharp := FindByScaleHash([]int{1, 3, 5, 6, 8, 10, 0}, nil)
	firstSyms := []string{}
	for _, r := range sharp {
		firstSyms = append(firstSyms, string(r.Entry.RootPianoKeySymbol[0]))
	}
	if !reflect.DeepEqual(firstSyms, []string{"P", "X", "Y", "Z", "Q", "F", "C"}) {
		t.Fatalf("SH sharp: %v", firstSyms)
	}
}
