package chord

import (
	"reflect"
	"testing"
)

// 基准向量全部来自 TS 实测探针（ts-dev/probe-chord.ts7，已删）。

func mustChord(t *testing.T, root int, chordFormulaId string) *Chord {
	t.Helper()
	chord, err := NewChord(root, chordFormulaId)
	if err != nil {
		t.Fatalf("NewChord(%d, %q) error: %v", root, chordFormulaId, err)
	}
	return chord
}

func mustPianoKeyIds(t *testing.T, chord *Chord) []int {
	t.Helper()
	pianoKeyIds, err := chord.PianoKeyIds()
	if err != nil {
		t.Fatalf("PianoKeyIds() error: %v", err)
	}
	return pianoKeyIds
}

func assertPianoKeyIds(t *testing.T, chord *Chord, want []int) {
	t.Helper()
	if got := mustPianoKeyIds(t, chord); !reflect.DeepEqual(got, want) {
		t.Errorf("pianoKeyIds = %v, want %v", got, want)
	}
}

func assertSymbol(t *testing.T, chord *Chord, want string) {
	t.Helper()
	if got := chord.ScoreSymbol(); got != want {
		t.Errorf("scoreSymbol = %q, want %q", got, want)
	}
}

func assertDesc(t *testing.T, chord *Chord, want string) {
	t.Helper()
	got, err := chord.SimpleDescription()
	if err != nil {
		t.Fatalf("SimpleDescription() error: %v", err)
	}
	if got != want {
		t.Errorf("simpleDescription = %q, want %q", got, want)
	}
}

func TestBasicFormulas(t *testing.T) {
	chord := mustChord(t, 0, "maj3")
	if chord.BaseSymbol() != "" || chord.CnName() != "大三" || chord.ChordFormulaId() != "maj3" {
		t.Errorf("maj3 meta: baseSymbol=%q cnName=%q", chord.BaseSymbol(), chord.CnName())
	}
	if chord.IsTransformed() {
		t.Error("maj3 should not be transformed")
	}
	assertPianoKeyIds(t, chord, []int{0, 4, 7})
	assertSymbol(t, chord, "")
	assertDesc(t, chord, "C4,E4,G4")
	if notesNum, _ := chord.NotesNum(); notesNum != 3 {
		t.Errorf("notesNum = %d, want 3", notesNum)
	}

	min7 := mustChord(t, 9, "min7")
	assertPianoKeyIds(t, min7, []int{9, 0, 4, 7})
	sorted, err := min7.PianoKeyIdsSorted()
	if err != nil || !reflect.DeepEqual(sorted, []int{0, 4, 7, 9}) {
		t.Errorf("min7 sorted = %v err=%v", sorted, err)
	}
	assertSymbol(t, min7, "m7")

	dim7 := mustChord(t, 3, "dim7")
	assertPianoKeyIds(t, dim7, []int{3, 6, 9, 0})
	assertSymbol(t, dim7, "°7")

	aug3 := mustChord(t, 8, "aug3")
	assertPianoKeyIds(t, aug3, []int{8, 0, 4})
	assertSymbol(t, aug3, "+")

	dom13 := mustChord(t, 10, "dom13")
	assertPianoKeyIds(t, dom13, []int{10, 2, 5, 8, 0, 3, 7})
	assertSymbol(t, dom13, "13")

	maj7s11 := mustChord(t, 1, "maj7#11")
	assertPianoKeyIds(t, maj7s11, []int{1, 5, 8, 0, 7})

	minmaj7 := mustChord(t, 6, "minmaj7")
	assertPianoKeyIds(t, minmaj7, []int{6, 9, 1, 5})
	assertSymbol(t, minmaj7, "mM7")

	s6sus4 := mustChord(t, 0, "6sus4")
	assertPianoKeyIds(t, s6sus4, []int{0, 5, 7, 9})

	addS11 := mustChord(t, 0, "add#11")
	assertPianoKeyIds(t, addS11, []int{0, 4, 7, 6})
}

func TestTransforms(t *testing.T) {
	// #5 + b9：min 值与 aug 值各归其桶 → 7(add9;#5)
	chord := mustChord(t, 0, "dom7")
	chord.Set("#5")
	chord.Set("b9")
	panel := chord.IntervalPanel()
	want := map[int]string{3: "maj", 5: "aug", 7: "min", 9: "min"}
	if !reflect.DeepEqual(panel, want) {
		t.Errorf("panel = %v, want %v", panel, want)
	}
	assertPianoKeyIds(t, chord, []int{0, 4, 8, 10, 1})
	assertSymbol(t, chord, "7(add9;#5)")

	// 2#（后缀升号）
	sharpTwoChord := mustChord(t, 0, "dom7")
	sharpTwoChord.Set("2#")
	assertSymbol(t, sharpTwoChord, "7(#2)")
	assertPianoKeyIds(t, sharpTwoChord, []int{0, 3, 4, 7, 10})

	// B2（大写 B 归一为 b）
	addTwoChord := mustChord(t, 0, "dom7")
	addTwoChord.Set("B2")
	assertSymbol(t, addTwoChord, "7(add2)")
	assertPianoKeyIds(t, addTwoChord, []int{0, 1, 4, 7, 10})

	// omit5
	omitFiveChord := mustChord(t, 0, "maj7")
	omitFiveChord.SetOmit(5)
	assertSymbol(t, omitFiveChord, "M7(omit5)")
	assertPianoKeyIds(t, omitFiveChord, []int{0, 4, 11})

	// sus4：baseSymbol 被丢弃（TS 实测行为）
	susFourChord := mustChord(t, 0, "dom7")
	susFourChord.SetSus(4)
	assertSymbol(t, susFourChord, "sus4")
	assertPianoKeyIds(t, susFourChord, []int{0, 5, 7, 10})

	// sus2
	susTwoChord := mustChord(t, 0, "maj3")
	susTwoChord.SetSus(2)
	assertSymbol(t, susTwoChord, "sus2")
	assertPianoKeyIds(t, susTwoChord, []int{0, 2, 7})

	// sus2 + add4 → sus2(add4)
	susTwoAddFourChord := mustChord(t, 0, "dom7")
	susTwoAddFourChord.SetSus(2)
	susTwoAddFourChord.SetNum(4)
	assertSymbol(t, susTwoAddFourChord, "sus2(add4)")
	assertPianoKeyIds(t, susTwoAddFourChord, []int{0, 2, 5, 7, 10})

	// set(7) on maj3 → (add7)
	addSevenChord := mustChord(t, 0, "maj3")
	addSevenChord.SetNum(7)
	assertSymbol(t, addSevenChord, "(add7)")
	assertPianoKeyIds(t, addSevenChord, []int{0, 4, 7, 11})

	// set(2) → (add2)
	bareAddTwoChord := mustChord(t, 0, "maj3")
	bareAddTwoChord.SetNum(2)
	assertSymbol(t, bareAddTwoChord, "(add2)")

	// b3 替换 → (add3)（min 值也进 adds 桶）
	addThreeChord := mustChord(t, 0, "maj3")
	addThreeChord.Set("b3")
	assertSymbol(t, addThreeChord, "(add3)")
	assertPianoKeyIds(t, addThreeChord, []int{0, 3, 7})

	// 9 11 13 三连
	extendedChord := mustChord(t, 0, "dom7")
	extendedChord.SetNum(9)
	extendedChord.SetNum(11)
	extendedChord.SetNum(13)
	assertSymbol(t, extendedChord, "7(add9,11,13)")
	assertPianoKeyIds(t, extendedChord, []int{0, 4, 7, 10, 2, 5, 9})

	// #11 on min7@5
	sharpElevenChord := mustChord(t, 5, "min7")
	sharpElevenChord.Set("#11")
	assertSymbol(t, sharpElevenChord, "m7(#11)")
	assertPianoKeyIds(t, sharpElevenChord, []int{5, 8, 0, 3, 11})
	assertDesc(t, sharpElevenChord, "F4,G♯4,C4,D♯4,B4")

	// 复合 + 清空往返
	clearTargetChord := mustChord(t, 0, "dom7")
	clearTargetChord.Set("#5")
	clearTargetChord.Set("b9")
	clearTargetChord.SetOmit(5)
	assertSymbol(t, clearTargetChord, "7(add9;omit5)")
	assertPianoKeyIds(t, clearTargetChord, []int{0, 4, 10, 1})
	clearTargetChord.ClearTransform()
	if clearTargetChord.IsTransformed() {
		t.Error("cleared chord should not be transformed")
	}
	assertSymbol(t, clearTargetChord, "7")
	assertPianoKeyIds(t, clearTargetChord, []int{0, 4, 7, 10})
}

func TestEdgeSemantics(t *testing.T) {
	// set(8) 数字路径：无校验、静默 no-op
	chord := mustChord(t, 0, "maj3")
	chord.SetNum(8)
	if chord.IsTransformed() {
		t.Error("set(8) should be a silent no-op")
	}
	assertSymbol(t, chord, "")
	assertPianoKeyIds(t, chord, []int{0, 4, 7})

	// omit(8)：动态键照写 → (omit8)，面板与键集不变
	sharpTwoChord := mustChord(t, 0, "maj3")
	sharpTwoChord.SetOmit(8)
	if !sharpTwoChord.IsTransformed() {
		t.Error("omit(8) should count as transformed")
	}
	assertSymbol(t, sharpTwoChord, "(omit8)")
	assertPianoKeyIds(t, sharpTwoChord, []int{0, 4, 7})

	// setSus(5)：无校验，5≠2 → 5 度记 p
	addTwoChord := mustChord(t, 0, "dom7")
	addTwoChord.SetSus(5)
	assertSymbol(t, addTwoChord, "7(add5;omit3)")
	assertPianoKeyIds(t, addTwoChord, []int{0, 7, 10})

	// set("13") / set("#13")
	omitFiveChord := mustChord(t, 0, "maj3")
	omitFiveChord.Set("13")
	assertSymbol(t, omitFiveChord, "(add13)")
	susFourChord := mustChord(t, 0, "maj3")
	susFourChord.Set("#13")
	if got := susFourChord.IntervalPanel()[13]; got != "aug" {
		t.Errorf("set(#13) panel[13] = %q, want aug", got)
	}
	assertPianoKeyIds(t, susFourChord, []int{0, 4, 7, 10})

	// 根音音符
	susTwoChord := mustChord(t, 0, "maj3")
	if rootNotes := susTwoChord.GetRootNotes(3); len(rootNotes) != 1 || rootNotes[0].SimpleDescription() != "C3" {
		t.Errorf("rootNotes@3 = %v", rootNotes)
	}
}

func TestErrors(t *testing.T) {
	if _, err := NewChord(12, "maj3"); err == nil || err.Error() != "rootPianoKeyId must be between 0 and 11" {
		t.Errorf("root=12 err = %v", err)
	}
	if _, err := NewChord(-1, "maj3"); err == nil || err.Error() != "rootPianoKeyId must be between 0 and 11" {
		t.Errorf("root=-1 err = %v", err)
	}
	if _, err := NewChord(0, "xxx"); err == nil || err.Error() != "Chord formula metadata not found: \"xxx\"" {
		t.Errorf("badFormula err = %v", err)
	}
	chord := mustChord(t, 0, "maj3")
	if _, err := chord.Set("1"); err == nil || err.Error() != "Invalid degree: 1" {
		t.Errorf("set(1) err = %v", err)
	}
	if _, err := chord.Set("x"); err == nil || err.Error() != "Invalid degree input: \"x\"" {
		t.Errorf("set(x) err = %v", err)
	}
	if _, err := chord.Set(""); err == nil || err.Error() != "Invalid degree input: \"\"" {
		t.Errorf("set('') err = %v", err)
	}
}
