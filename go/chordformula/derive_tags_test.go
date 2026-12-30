package chordformula

import (
	"reflect"
	"testing"

	"github.com/guohub8080/music12/go/v6/data"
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

// TestDeriveSkeletonBijection — 验证 97 条公式与 18 骨架双射 0 碰撞、0 差异。
func TestDeriveSkeletonBijection(t *testing.T) {
	seenKeys := map[string]string{}
	skelCount := 0
	for i := range data.ChordFormulas {
		f := &data.ChordFormulas[i]
		d := DeriveSkeleton(f.IntervalList)
		if string(d.SkeletonId) != f.SkeletonId || string(d.TriadSkeletonId) != f.TriadSkeletonId || d.IsSkeleton != f.IsSkeleton {
			t.Errorf("%s: skeleton mismatch got %+v want (%s, %s, %v)", f.Id, d, f.SkeletonId, f.TriadSkeletonId, f.IsSkeleton)
		}
		if len(d.Decorations) != len(f.Decorations) {
			t.Errorf("%s: decorations len got %v want %v", f.Id, d.Decorations, f.Decorations)
		}
		for k, v := range f.Decorations {
			if d.Decorations[k] != v {
				t.Errorf("%s: decoration[%d] got %q want %q", f.Id, k, d.Decorations[k], v)
			}
		}
		if d.IsSkeleton {
			skelCount++
		}
		key := SerializeSkeletonDecorationKey(d.SkeletonId, d.Decorations)
		if prev, dup := seenKeys[key]; dup {
			t.Errorf("collision on %s: %s and %s", key, prev, f.Id)
		}
		seenKeys[key] = f.Id
		hit := MatchFormulaBySkeleton(d.SkeletonId, d.Decorations)
		if hit == nil || hit.Id != f.Id {
			t.Errorf("MatchFormulaBySkeleton(%s) got %v", f.Id, hit)
		}
	}
	if skelCount != 18 {
		t.Errorf("skeleton count = %d, want 18", skelCount)
	}
	if len(seenKeys) != 97 {
		t.Errorf("unique bijection keys = %d, want 97", len(seenKeys))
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
	// maj3add2 → chord3, maj, add
	got = DeriveTags([]data.IntervalRef{{Type: "maj", Num: 2}, {Type: "maj", Num: 3}, {Type: "p", Num: 5}})
	want = []string{"chord3", "maj", "add"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("maj3add2: got %v want %v", got, want)
	}
}
