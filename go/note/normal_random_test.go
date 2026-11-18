package note

import "testing"

// TestGetNormalRandomNote — 17 条常用池，200 次抽样 |alter| ≤ 1。
func TestGetNormalRandomNote(t *testing.T) {
	rng := NewDefaultRng()
	for i := 0; i < 200; i++ {
		n, err := GetNormalRandomNote(rng, nil)
		if err != nil {
			t.Fatalf("iter %d: %v", i, err)
		}
		if n.Alter() > 1 || n.Alter() < -1 {
			t.Fatalf("iter %d: alter %d out of normal range", i, n.Alter())
		}
	}
	// 固定八度
	cfg := &RandomNoteConfig{}
	five := 5
	cfg.Octave = &OctaveChoice{Value: five}
	n, err := GetNormalRandomNote(rng, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if n.Octave != 5 {
		t.Errorf("octave = %d want 5", n.Octave)
	}
}
