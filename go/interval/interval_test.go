package interval

import (
	"errors"
	"testing"

	"github.com/guohub8080/music12/go/v6/note"
)

func mustNew(t *testing.T, typ string, num int) *Interval {
	t.Helper()
	iv, err := NewInterval(typ, num)
	if err != nil {
		t.Fatalf("NewInterval(%s,%d): %v", typ, num, err)
	}
	return iv
}

func descs(ivs []*Interval) []string {
	out := []string{}
	for _, iv := range ivs {
		out = append(out, iv.SimpleDescription())
	}
	return out
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// 基准向量来自 TS 实测（ts-dev/probe-int.ts7）。
func TestNewIntervalFields(t *testing.T) {
	p8 := mustNew(t, "p", 8)
	if p8.NumWithinOctave != 1 || p8.LogicOctaveGap != 1 || p8.FactOctaveGap != 1 ||
		p8.SemitoneGap != 12 || p8.SemitoneClockPosition != 0 || p8.SemitoneGapWithinOctave != 0 {
		t.Errorf("p8 fields wrong: %+v", p8)
	}
	maj3 := mustNew(t, "maj", 3)
	if maj3.SemitoneGap != 4 || maj3.CnPrefix != "大" || !maj3.IsNatural || maj3.SemitoneClockPosition != 4 {
		t.Errorf("maj3 fields wrong: %+v", maj3)
	}
	aug7 := mustNew(t, "aug", 7)
	if aug7.SemitoneGap != 12 || aug7.LogicOctaveGap != 0 || aug7.FactOctaveGap != 1 {
		t.Errorf("aug7 fields wrong: %+v", aug7)
	}
	if got := mustNew(t, "p", 15).SimpleDescription(); got != "纯十五度" {
		t.Errorf("p15 = %q", got)
	}
	if got := mustNew(t, "maj", 10).SimpleDescription(); got != "大十度" {
		t.Errorf("maj10 = %q", got)
	}
	if got := mustNew(t, "aug", 22).SimpleDescription(); got != "增二十二度" {
		t.Errorf("aug22 = %q", got)
	}
}

func TestNewIntervalErrors(t *testing.T) {
	if _, err := NewInterval("p", 0); !errors.Is(err, ErrIntervalNumber) {
		t.Errorf("p0 err = %v", err)
	}
	if _, err := NewInterval("maj", 1); !errors.Is(err, ErrIntervalMismatch) {
		t.Errorf("maj1 err = %v", err)
	}
	// dim1 表内存在可构造（负音程），仅在 EqualIntervals 中被拦
	if _, err := NewInterval("dim", 1); err != nil {
		t.Errorf("dim1 should construct, got %v", err)
	}
}

func TestEqualIntervals(t *testing.T) {
	cases := []struct {
		typ  string
		num  int
		want []string
	}{
		{"p", 8, []string{"纯八度", "减九度", "增七度"}},
		{"dim", 9, []string{"纯八度", "减九度", "增七度"}},
		{"aug", 4, []string{"倍增三度", "增四度", "减五度", "倍减六度"}},
		{"p", 1, []string{"纯一度", "减二度"}},
		{"min", 3, []string{"增二度", "小三度", "倍减四度"}},
	}
	for _, c := range cases {
		ivs, err := mustNew(t, c.typ, c.num).EqualIntervals(EqualOptions{})
		if err != nil {
			t.Fatalf("Equal(%s%d): %v", c.typ, c.num, err)
		}
		if !eq(descs(ivs), c.want) {
			t.Errorf("Equal(%s%d) = %v, want %v", c.typ, c.num, descs(ivs), c.want)
		}
	}
	ivs, err := mustNew(t, "aug", 4).EqualIntervals(EqualOptions{IsSelfTypeExcluded: true})
	if err != nil || !eq(descs(ivs), []string{"倍增三度", "减五度", "倍减六度"}) {
		t.Errorf("aug4 self-excluded = %v err=%v", descs(ivs), err)
	}
	ivs, _ = mustNew(t, "aug", 4).EqualIntervals(EqualOptions{IsAugDimExcluded: true, IsDoubleAugDimExcluded: true})
	if len(ivs) != 0 {
		t.Errorf("aug4 type-excluded = %v, want empty", descs(ivs))
	}
	ivs, _ = mustNew(t, "p", 1).EqualIntervals(EqualOptions{IsAugDimExcluded: true})
	if !eq(descs(ivs), []string{"纯一度"}) {
		t.Errorf("p1 augDimExcluded = %v", descs(ivs))
	}
	if _, err := mustNew(t, "dim", 1).EqualIntervals(EqualOptions{}); !errors.Is(err, ErrDiminishedFirst) {
		t.Errorf("dim1 equal err = %v", err)
	}
	if _, err := mustNew(t, "dim-", 2).EqualIntervals(EqualOptions{}); !errors.Is(err, ErrDoubleDimSecond) {
		t.Errorf("dim-2 equal err = %v", err)
	}
}

func TestGetIntervalBySemitoneGap(t *testing.T) {
	cases := []struct {
		gap  int
		want []string
	}{
		{0, []string{"纯一度"}}, {1, []string{"小二度"}}, {2, []string{"大二度"}},
		{6, []string{"增四度", "减五度"}}, {7, []string{"纯五度"}}, {12, []string{"纯八度"}},
		{13, []string{"小九度"}}, {19, []string{"纯十二度"}}, {24, []string{"纯十五度"}},
		{25, []string{"小十六度"}}, {-7, []string{"纯五度"}},
	}
	for _, c := range cases {
		ivs, err := GetIntervalBySemitoneGap(c.gap)
		if err != nil {
			t.Fatalf("gap %d: %v", c.gap, err)
		}
		if !eq(descs(ivs), c.want) {
			t.Errorf("gap %d = %v, want %v", c.gap, descs(ivs), c.want)
		}
	}
}

func TestGetIntervalByComparingNotes(t *testing.T) {
	n := func(step string, alter, octave int) *note.Note {
		nt, err := note.NewNote(step, alter, octave)
		if err != nil {
			t.Fatalf("note %s%d/%d: %v", step, alter, octave, err)
		}
		return nt
	}
	cases := []struct {
		a, b note.Note
		want string
	}{
		{*n("C", 0, 4), *n("C", 0, 4), "纯一度"},
		{*n("C", 0, 4), *n("E", 0, 4), "大三度"},
		{*n("C", 0, 4), *n("G", 0, 4), "纯五度"},
		{*n("C", 0, 4), *n("B", 1, 3), "减二度"}, // 等音：B♯3 ≡ C4
		{*n("C", 0, 4), *n("C", -1, 4), "增一度"},
		{*n("C", 0, 4), *n("D", -1, 4), "小二度"},
		{*n("C", 0, 4), *n("D", -2, 4), "减二度"},
		{*n("C", 0, 4), *n("B", -1, 3), "大二度"},
		{*n("C", 0, 4), *n("D", 0, 5), "大九度"},
		{*n("C", 0, 4), *n("B", 0, 3), "小二度"},
		{*n("E", -1, 4), *n("C", -1, 5), "小六度"},
		{*n("C", 0, 4), *n("B", -2, 3), "增二度"},
	}
	for _, c := range cases {
		iv, err := GetIntervalByComparingNotes(&c.a, &c.b)
		if err != nil {
			t.Fatalf("cmp %v→%v: %v", c.a.SimpleDescription(), c.b.SimpleDescription(), err)
		}
		if got := iv.SimpleDescription(); got != c.want {
			t.Errorf("cmp %s→%s = %q, want %q",
				c.a.SimpleDescription(), c.b.SimpleDescription(), got, c.want)
		}
	}
}

func TestDegreeAndPure(t *testing.T) {
	if d, _ := GetIntervalDegreeByStep("C", "A", true); d != 6 {
		t.Errorf("C→A up = %d", d)
	}
	if d, _ := GetIntervalDegreeByStep("C", "A", false); d != 3 {
		t.Errorf("C→A down = %d", d)
	}
	if d, _ := GetIntervalDegreeByStep("C", "C", true); d != 1 {
		t.Errorf("C→C = %d", d)
	}
	if d, _ := GetIntervalDegreeByStep("C", "B", true); d != 7 {
		t.Errorf("C→B = %d", d)
	}
	degrees := []int{1, 2, 3, 4, 5, 8, 9, 11, 12, 15}
	want := []bool{true, false, false, true, true, true, false, true, true, true}
	for i, w := range want {
		got, err := IsPureInterval(degrees[i])
		if err != nil || got != w {
			t.Errorf("IsPure(%d) = %v (err %v), want %v", degrees[i], got, err, w)
		}
	}
	if _, err := IsPureInterval(0); !errors.Is(err, ErrIntervalNumber) {
		t.Errorf("IsPure(0) err = %v", err)
	}
}

func TestIntervalSlide(t *testing.T) {
	if s, _ := IntervalSlide145("p", 1); s != "aug" {
		t.Errorf("p+1 = %s", s)
	}
	if s, _ := IntervalSlide145("p", 2); s != "aug+" {
		t.Errorf("p+2 = %s", s)
	}
	if _, err := IntervalSlide145("dim-", -1); !errors.Is(err, ErrIntervalBeyond) {
		t.Errorf("dim--1 err = %v", err)
	}
	if s, _ := IntervalSlide2367("maj", -1); s != "min" {
		t.Errorf("maj-1 = %s", s)
	}
	if s, _ := IntervalSlide2367("maj", 2); s != "aug+" {
		t.Errorf("maj+2 = %s", s)
	}
	if _, err := IntervalSlide2367("maj", 3); !errors.Is(err, ErrIntervalBeyond) {
		t.Errorf("maj+3 err = %v", err)
	}
}
