package chord

import (
	"reflect"
	"testing"
)

// TestGetChordTransformByPianoKeyIds — TS 探针向量（probe-gap2）。
func TestGetChordTransformByPianoKeyIds(t *testing.T) {
	// C7 面板：1=C, 3=E, 5=G, 7=Bb
	panel := map[int]int{1: 0, 3: 4, 5: 7, 7: 10}
	origin := OriginChordInfo{RootNotePianoKeyId: 0, NotesPanel: panel}

	// 给定 [C, E, Bb]（缺 G）→ omit [5]
	r1 := GetChordTransformByPianoKeyIds(origin, []int{0, 4, 10})
	want1 := TransformResult{Omit: []int{5}, Min: []int{}, Maj: []int{}, P: []int{}, Dim: []int{}, Aug: []int{}}
	if !reflect.DeepEqual(r1, want1) {
		t.Errorf("transform1: got %+v want %+v", r1, want1)
	}

	// 给定 [C, E, G, Bb, C#, Eb] → min [2,3]
	r2 := GetChordTransformByPianoKeyIds(origin, []int{0, 4, 7, 10, 1, 3})
	want2 := TransformResult{Omit: []int{}, Min: []int{2, 3}, Maj: []int{}, P: []int{}, Dim: []int{}, Aug: []int{}}
	if !reflect.DeepEqual(r2, want2) {
		t.Errorf("transform2: got %+v want %+v", r2, want2)
	}

	// 完全一致 → 六桶全空
	r3 := GetChordTransformByPianoKeyIds(origin, []int{0, 4, 7, 10})
	if len(r3.Omit)+len(r3.Min)+len(r3.Maj)+len(r3.P)+len(r3.Dim)+len(r3.Aug) != 0 {
		t.Errorf("transform3: expect all-empty, got %+v", r3)
	}

	// 增四度入 aug 桶：给定加 F# (6) → aug [4]
	r4 := GetChordTransformByPianoKeyIds(origin, []int{0, 4, 7, 10, 6})
	if !reflect.DeepEqual(r4.Aug, []int{4}) {
		t.Errorf("transform4 aug: got %v want [4]", r4.Aug)
	}
}
