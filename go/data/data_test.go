package data

import "testing"

// 表规模与烘焙表端到端探针（与 rust/tests/parity.rs 对拍）。
func TestTableSizes(t *testing.T) {
	if len(Notes) != 35 {
		t.Fatalf("Notes len = %d, want 35", len(Notes))
	}
	if len(Intervals) != 39 {
		t.Fatalf("Intervals len = %d, want 39", len(Intervals))
	}
	if len(ChordFormulas) != 97 {
		t.Fatalf("ChordFormulas len = %d, want 97", len(ChordFormulas))
	}
	if len(ScaleModes) != 63 {
		t.Fatalf("ScaleModes len = %d, want 63", len(ScaleModes))
	}
	if len(SpecialSets) != 117 {
		t.Fatalf("SpecialSets len = %d, want 117", len(SpecialSets))
	}
	if len(Fifth) != 42 {
		t.Fatalf("Fifth len = %d, want 42", len(Fifth))
	}
}

func TestChordHashCegBucket(t *testing.T) {
	// C-E-G 键集掩码 0x91；桶内应含 maj3@0 读法
	var bucket *MaskedChordEntries
	for i := range ChordHash3 {
		if ChordHash3[i].Mask == 0x091 {
			bucket = &ChordHash3[i]
			break
		}
	}
	if bucket == nil {
		t.Fatal("C-E-G bucket (mask 0x91) not found in ChordHash3")
	}
	hit := false
	for _, e := range bucket.Entries {
		if e.PianoKeyIdRoot == 0 && e.FormulaId == "maj3" && e.IsChordFormula {
			hit = true
		}
	}
	if !hit {
		t.Fatal("maj3@0 reading missing from C-E-G bucket")
	}
}

// 哨兵防线（AGENTS 教训）：理论调 circleID = -1 是「无座位」标记。
// 移植版消费端必须显式检查，禁止直接当圈位索引用。
func TestFifthSentinelDocumented(t *testing.T) {
	nSentinel := 0
	for _, f := range Fifth {
		if f.CircleId == -1 {
			nSentinel++
			if !f.IsTonicReplaced {
				t.Fatalf("sentinel row without replacement: %+v", f)
			}
		}
	}
	if nSentinel != 12 {
		t.Fatalf("theoretical-key sentinel rows = %d, want 12", nSentinel)
	}
}
