// Package fifth — 五度圈（CircleOfFifths）移植。
//
// 行为基准：typescript/CircleOfFifths/cls/CircleClass.ts + methods/getFifthCircleByAlter.ts。
// 数据驱动：data.Fifth（42 条调号裁决表）。
//
// 哨兵值防线（历史 bug 教训，spec 已固化）：
// 理论调（|rawStaveAlters| ≥ 8）的 CircleId = -1 是「无座位」墓碑标记。
// 直接喂给位置计算会被取模成 11（F 位）静默返回错误数据——
// GetFifthCircleByAlter 必须显式抛错并附等音实用调号。
package fifth

import (
	"fmt"

	"github.com/guohub8080/music12/go/v6/data"
)

// SHARP_ORDER 升号添加顺序（F→C→G→D→A→E→B）。
var SHARP_ORDER = [7]string{"F", "C", "G", "D", "A", "E", "B"}

// FLAT_ORDER 降号添加顺序（B→E→A→D→G→C→F）。
var FLAT_ORDER = [7]string{"B", "E", "A", "D", "G", "C", "F"}

// CircleOfFifths 五度圈位置。base10 值 = 圈数×12 + 圈位。
type CircleOfFifths struct {
	base10 int
}

// NewCircleOfFifths 构造位置（0-11 常用；>11 或 <0 按十二进制进位解释）。
func NewCircleOfFifths(initialPosition int) CircleOfFifths {
	return CircleOfFifths{base10: initialPosition}
}

// Location 圈位（0-11，恒为非负——十二进制低位）。
func (circle CircleOfFifths) Location() int {
	return ((circle.base10 % 12) + 12) % 12
}

// CircleNumber 绕圈数（Math.floor 语义，可为负）。
func (circle CircleOfFifths) CircleNumber() int {
	return floorDiv12(circle.base10)
}

// Base10 原始十二进制值。
func (circle CircleOfFifths) Base10() int {
	return circle.base10
}

// Move 移动（正=顺时针加升号，负=逆时针加降号）；0 返回自身副本。
func (circle CircleOfFifths) Move(num int) CircleOfFifths {
	if num == 0 {
		return circle
	}
	return NewCircleOfFifths(circle.base10 + num)
}

func inRange(entry data.FifthData, location int) bool {
	return entry.CircleId >= 0 && entry.CircleId <= 12 && entry.CircleId == location
}

// MajCircle 该位置的大调记录。
func (circle CircleOfFifths) MajCircle() []data.FifthData {
	out := []data.FifthData{}
	for _, entry := range data.Fifth {
		if inRange(entry, circle.Location()) && entry.Mode == "major" {
			out = append(out, entry)
		}
	}
	return out
}

// MinCircle 该位置的小调（关系小调）记录。
func (circle CircleOfFifths) MinCircle() []data.FifthData {
	out := []data.FifthData{}
	for _, entry := range data.Fifth {
		if inRange(entry, circle.Location()) && entry.Mode == "minor" {
			out = append(out, entry)
		}
	}
	return out
}

// Current 该位置全部调性记录（大小调并列）。
func (circle CircleOfFifths) Current() []data.FifthData {
	out := []data.FifthData{}
	for _, entry := range data.Fifth {
		if inRange(entry, circle.Location()) {
			out = append(out, entry)
		}
	}
	return out
}

// GetNormalMajorStep 指定圈位的正常大调主音（非等音替换拼写）。
func GetNormalMajorStep(circleID int) (string, error) {
	for _, entry := range data.Fifth {
		if entry.CircleId >= 0 && entry.CircleId <= 12 && entry.Mode == "major" &&
			entry.CircleId == circleID && entry.IsTonicNormal {
			return entry.ActualNoteStep, nil
		}
	}
	return "", fmt.Errorf("No normal major scale found at circleID %d", circleID)
}

// GetFifthCircleByAlter 调号数（正=升号数，负=降号数）→ 圈位。
//
// 理论调（|alter| ≥ 8，circleID=-1 哨兵）显式抛错，错误附等音实用调号
// （alter - 12×sign(alter)）。表中不存在的调号抛 No circle found。
func GetFifthCircleByAlter(alter int) (CircleOfFifths, error) {
	for _, entry := range data.Fifth {
		if entry.RawStaveAlters == alter {
			if entry.CircleId == -1 {
				enharmonic := alter - 12*sign(alter)
				return CircleOfFifths{}, fmt.Errorf(
					"Alter %d is a theoretical key (double sharps/flats in its signature) and has no circle-of-fifths position. Use the enharmonic practical signature %d instead.",
					alter, enharmonic)
			}
			return NewCircleOfFifths(entry.CircleId), nil
		}
	}
	return CircleOfFifths{}, fmt.Errorf("No circle found for alter value %d.", alter)
}

func sign(value int) int {
	if value > 0 {
		return 1
	}
	if value < 0 {
		return -1
	}
	return 0
}

func floorDiv12(x int) int {
	quotient := x / 12
	if x%12 != 0 && (x < 0) != (12 < 0) {
		quotient--
	}
	return quotient
}
