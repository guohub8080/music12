package find

import (
	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/data"
)

// RestoreSet — set 条目 → *SetEntity；chord 条目返回 nil。
func RestoreSet(entry data.HashEntry) *SetEntity {
	return chord.RestoreSet(entry)
}

// RestoreChord — chord 条目 → 规范 18 骨架 *chord.Chord 实例（按 omit → sharp → flat → add 回放变换）。
func RestoreChord(entry data.HashEntry) (*chord.Chord, error) {
	return chord.RestoreChord(entry)
}

// RestoreChordIds — chord 条目 → 基础公式键集（去重升序）；set 条目返回 nil。
func RestoreChordIds(entry data.HashEntry) []int {
	return chord.RestoreChordIds(entry)
}

// RenderTransform — 变换原子 → 显示串（omit5 ♭9 ♯11 add2，空格连接；括号由调用方加）。
func RenderTransform(transform []data.TransformKV) string {
	return chord.RenderTransform(transform)
}
