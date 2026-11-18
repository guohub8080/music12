package note

import (
	"math/rand"
	"testing"
)

type fixedRng struct{ v int }

func (f fixedRng) Intn(n int) int { return f.v % n }

func TestGetNoteByPianoKeyId(t *testing.T) {
	white, err := GetNoteByPianoKeyId(0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(white) != 1 || white[0].Step() != "C" {
		t.Errorf("pk0: %v", white)
	}
	black, _ := GetNoteByPianoKeyId(1, nil)
	if len(black) != 2 {
		t.Errorf("pk1: %d", len(black))
	}
	// TS 实测：pk0 全等音 = C/B♯/D♭♭ 三条（JSDoc 示例写 [C4,B♯4] 与运行时不符，以运行时为准）
	complexAll, _ := GetNoteByPianoKeyId(0, &ByPianoKeyIdConfig{IsComplexIncluded: true})
	if len(complexAll) != 3 {
		t.Errorf("pk0 complex: %d", len(complexAll))
	}
	oct5 := 5
	withOct, _ := GetNoteByPianoKeyId(1, &ByPianoKeyIdConfig{Octave: &oct5})
	if withOct[0].Octave != 5 {
		t.Errorf("octave: %d", withOct[0].Octave)
	}
	if _, err := GetNoteByPianoKeyId(12, nil); err == nil || err.Error() != "pianoKeyId must be between 0 and 11." {
		t.Errorf("err: %v", err)
	}
}

func TestGetUpwardPianoKeyGap(t *testing.T) {
	if g := GetUpwardPianoKeyGap(0, 7); g != 7 {
		t.Errorf("C->G: %d", g)
	}
	if g := GetUpwardPianoKeyGap(7, 0); g != 5 {
		t.Errorf("G->C: %d", g)
	}
	if g := GetUpwardPianoKeyGap(0, 0); g != 0 {
		t.Errorf("C->C: %d", g)
	}
	if g := GetUpwardPianoKeyGap(11, 1); g != 2 {
		t.Errorf("B->C#: %d", g)
	}
}

func TestNormalizeOctave(t *testing.T) {
	if v, err := NormalizeOctave(fixedRng{0}, OctaveChoice{Value: 4}); err != nil || v != 4 {
		t.Errorf("scalar: %d %v", v, err)
	}
	if v, err := NormalizeOctave(fixedRng{2}, OctaveChoice{List: []int{3, 4, 5}}); err != nil || v != 5 {
		t.Errorf("list[2]: %d %v", v, err)
	}
	if _, err := NormalizeOctave(fixedRng{0}, OctaveChoice{List: []int{}}); err == nil || err.Error() != "Octave array must not be empty." {
		t.Errorf("empty list err: %v", err)
	}
}

func TestRandomNotes(t *testing.T) {
	rng := fixedRng{0}
	white, err := GetWhiteRandomNote(rng, nil)
	if err != nil {
		t.Fatal(err)
	}
	if white.Alter() != 0 {
		t.Errorf("normal white must be alter 0: %+v", white.Meta)
	}
	black, err := GetBlackRandomNote(rng, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !black.IsBlack() || !black.IsNormal() {
		t.Errorf("normal black: %+v", black.Meta)
	}
	casual, err := GetCasualRandomNote(rng, nil)
	if err != nil {
		t.Fatal(err)
	}
	if casual.Octave != 4 {
		t.Errorf("default octave: %d", casual.Octave)
	}
	// isNormal=false 白键可含 Cb/Fb/E#/B#
	notNormal, err := GetWhiteRandomNote(fixedRng{7}, &RandomNoteConfig{})
	if err != nil {
		t.Fatal(err)
	}
	_ = notNormal
	// 遍历性检查：rng 扫过全部索引，白键非 normal 池仍只出白键
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 200; i++ {
		n, err := GetWhiteRandomNote(r, &RandomNoteConfig{IsNormal: boolPtr(false)})
		if err != nil {
			t.Fatal(err)
		}
		if n.IsBlack() {
			t.Fatalf("white pool leaked black: %+v", n.Meta)
		}
		b, err := GetBlackRandomNote(r, &RandomNoteConfig{IsNormal: boolPtr(false)})
		if err != nil {
			t.Fatal(err)
		}
		if !b.IsBlack() {
			t.Fatalf("black pool leaked white: %+v", b.Meta)
		}
	}
}

func boolPtr(b bool) *bool { return &b }
