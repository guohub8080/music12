package chordformula

import (
	"reflect"
	"testing"

	"github.com/guohub8080/music12/go/v5/data"
)

// TestDeriveTagsFullTable — 全 97 条公式：运行时推导必须与烘焙 tags 逐条一致
// （镜像 TS 侧「0 遗漏、0 歧义」验证；tags 由同一算法在编译期生成）。
func TestDeriveTagsFullTable(t *testing.T) {
	for i := range data.ChordFormulas {
		f := &data.ChordFormulas[i]
		got := DeriveTags(f.IntervalList)
		if !reflect.DeepEqual(got, f.Tags) {
			t.Errorf("%s: got %v want %v", f.Id, got, f.Tags)
		}
	}
}

// TestDeriveTagsVectors — JSDoc 示例向量。
func TestDeriveTagsVectors(t *testing.T) {
	// dom9#5: [["maj",3],["aug",5],["min",7],["maj",9]] → chord9, dom, altered, sharp5
	got := DeriveTags([]data.IntervalRef{{Type: "maj", Num: 3}, {Type: "aug", Num: 5}, {Type: "min", Num: 7}, {Type: "maj", Num: 9}})
	want := []string{"chord9", "dom", "altered", "sharp5"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("dom9#5: got %v want %v", got, want)
	}
	// sus2: [["maj",2],["p",5]] → sus, ext5
	got = DeriveTags([]data.IntervalRef{{Type: "maj", Num: 2}, {Type: "p", Num: 5}})
	want = []string{"sus", "ext5"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sus2: got %v want %v", got, want)
	}
}
