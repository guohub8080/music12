package data

import "testing"

// v6.0 表规模与烘焙表端到端探针（零实例巨表架构）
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
	if len(ScaleModes) != 45 {
		t.Fatalf("ScaleModes len = %d, want 45", len(ScaleModes))
	}
	if len(ScaleProfiles) != 63 {
		t.Fatalf("ScaleProfiles len = %d, want 63", len(ScaleProfiles))
	}
	if len(SpecialSets) != 117 {
		t.Fatalf("SpecialSets len = %d, want 117", len(SpecialSets))
	}
	if len(Fifth) != 42 {
		t.Fatalf("Fifth len = %d, want 42", len(Fifth))
	}
	if len(ScaleHash) != 126 {
		t.Fatalf("ScaleHash len = %d, want 126", len(ScaleHash))
	}
}

func TestChordFormulasAndHash(t *testing.T) {
	// maj3 baseKeyMask 0x091, skeletonId "maj3"
	if ChordFormulas[0].Id != "maj3" || ChordFormulas[0].BaseKeyMask != 0x091 || !ChordFormulas[0].IsSkeleton {
		t.Fatalf("unexpected maj3 formula: %+v", ChordFormulas[0])
	}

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
		if e.RootPianoKeyId == 0 && e.RootPianoKeySymbol == "C" && e.FormulaId == "maj3" && e.IsChordFormula {
			hit = true
		}
	}
	if !hit {
		t.Fatal("maj3@0 reading missing from C-E-G bucket")
	}
}

func TestScaleModesAndProfiles(t *testing.T) {
	// 检验 PROMETHEUS Forte 已修正为 6-34A，且 540 唯一读法覆盖 ScaleHash
	foundPrometheus := false
	for _, m := range ScaleModes {
		if m.Id == "PROMETHEUS" {
			foundPrometheus = true
			if m.Forte != "6-34A" {
				t.Fatalf("PROMETHEUS forte = %q, want 6-34A", m.Forte)
			}
		}
	}
	if !foundPrometheus {
		t.Fatal("PROMETHEUS missing from ScaleModes")
	}

	totalScaleReadings := 0
	for _, b := range ScaleHash {
		totalScaleReadings += len(b.Entries)
	}
	if totalScaleReadings != 540 {
		t.Fatalf("ScaleHash total readings = %d, want 540", totalScaleReadings)
	}
}

// 哨兵防线：理论调 circleID = -1 是「无座位」标记。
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
