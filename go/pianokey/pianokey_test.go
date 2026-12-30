package pianokey

import "testing"

func TestSymbols(t *testing.T) {
	want := [12]string{"C", "P", "D", "Q", "E", "F", "X", "G", "Y", "A", "Z", "B"}
	if Symbols != want {
		t.Fatalf("Symbols = %v, want %v", Symbols, want)
	}
	if Symbol(1) != "P" || Symbol(11) != "B" {
		t.Fatalf("Symbol(1)=%q Symbol(11)=%q", Symbol(1), Symbol(11))
	}
}

func TestIsBlack(t *testing.T) {
	for id := 0; id < 12; id++ {
		got, want := IsBlack(id), id == 1 || id == 3 || id == 6 || id == 8 || id == 10
		if got != want {
			t.Fatalf("IsBlack(%d) = %v, want %v", id, got, want)
		}
	}
}

func TestFromPitchInt(t *testing.T) {
	cases := []struct{ pv, oct, id int }{
		{48, 4, 0},    // C4
		{60, 5, 0},    // C5
		{47, 3, 11},   // B3（C♭4 的 pv 同为 47 —— 实际八度为 3）
		{0, 0, 0},     // C0
		{59, 4, 11},   // B4
		{-1, -1, 11},  // C♭0 = B-1
		{-2, -1, 10},  // C𝄫0 = B♭-1
		{-12, -1, 0},  // C-1
		{-13, -2, 11}, // B-2
	}
	for _, c := range cases {
		if o, i := FromPitchInt(c.pv); o != c.oct || i != c.id {
			t.Fatalf("FromPitchInt(%d) = (%d,%d), want (%d,%d)", c.pv, o, i, c.oct, c.id)
		}
	}
}

func TestMaskOf(t *testing.T) {
	if m := MaskOf([]int{0, 4, 7}); m != 0x091 {
		t.Fatalf("MaskOf(C,E,G) = %#x, want 0x91", m)
	}
	if m := MaskOf([]int{0, 1, 3, 4}); m != 0x1b { // bits 0,1,3,4 = 27
		t.Fatalf("MaskOf(C,P,Q,E) = %#x", m)
	}
	full := MaskOf([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
	if full != 0xfff {
		t.Fatalf("full mask = %#x", full)
	}
}
