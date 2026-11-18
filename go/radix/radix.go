// Package radix — 进制家族（镜像 typescript/common/radix，345 行语义全量）。
//
// 概念：pianoKey 之外的两组"钟"：
//   - 七进制（Base7）：音级/度数域，C=0..B=6，8 度进位 [1,1] 回根音字母
//   - 十二进制（Base12）：半音域，位置恒非负，圈数可负
//
// 音程/音阶级数从 1 开始，内部减 1 转换为从 0 开始（IntervalRadix/ScaleRadix）。
package radix

import "errors"

var (
	// ErrArrayLength — fromArray 数位对长度不是 2。
	ErrArrayLength = errors.New("Array length must be 2.")
	// ErrIntervalNumber — 音程数 < 1。
	ErrIntervalNumber = errors.New("Interval number must be greater than or equal to 1.")
	// ErrScaleDegreeNumber — 音阶级数 < 1。
	ErrScaleDegreeNumber = errors.New("Scale degree number must be greater than or equal to 1.")
)

// STEP_LIST — 音级字母表（C..B → 0..6）。注意与 pianoKeyId（D=2）不同域。
var STEP_LIST = [7]string{"C", "D", "E", "F", "G", "A", "B"}

// GetIndexByStep — 音名 → 音级索引；无效字母报错（镜像 getIndexByStep 文案）。
func GetIndexByStep(step string) (int, error) {
	for index, stepName := range STEP_LIST {
		if stepName == step {
			return index, nil
		}
	}
	return 0, errors.New("Invalid step: " + step)
}

// GetStepByIndex — 音级索引 → 音名。
func GetStepByIndex(index int) string {
	return STEP_LIST[index]
}

// ==================== 基类 ====================

// Radix — 任意进制数值，支持数位对分解。
type Radix struct {
	base10Value int
	radixBase   int
}

// NewRadix — 十进制值 + 进制基数。
func NewRadix(base10Value, radixBase int) Radix {
	return Radix{base10Value: base10Value, radixBase: radixBase}
}

// RadixFromArray — 从数位对 [高位, 低位] 创建。
func RadixFromArray(array []int, radixBase int) (Radix, error) {
	if len(array) != 2 {
		return Radix{}, ErrArrayLength
	}
	return NewRadix(array[0]*radixBase+array[1], radixBase), nil
}

// Base10 — 原始十进制值。
func (radix Radix) Base10() int { return radix.base10Value }

// RadixBase — 进制基数。
func (radix Radix) RadixBase() int { return radix.radixBase }

// DigitPair — [圈数, 位置]；位置永远非负（欧几里得除法）。
//
//	NewRadix(13, 12).DigitPair() → (1, 1)
//	NewRadix(13, 7).DigitPair()  → (1, 6)
//	NewRadix(-13, 7).DigitPair() → (-2, 1)
func (radix Radix) DigitPair() (circle, position int) {
	position = ((radix.base10Value % radix.radixBase) + radix.radixBase) % radix.radixBase
	circle = (radix.base10Value - position) / radix.radixBase
	return circle, position
}

// GetGap — 与另一个 Radix 的差值（other - this）。
func (radix Radix) GetGap(otherRadix Radix) int {
	return otherRadix.base10Value - radix.base10Value
}

// Add — 加法，返回新实例。
func (radix Radix) Add(num int) Radix {
	return NewRadix(radix.base10Value+num, radix.radixBase)
}

// ==================== 七进制 ====================

// Base7Radix — 七进制数（音阶级数计算，7 个自然音级）。
type Base7Radix struct{ Radix }

// NewBase7 — 十进制值。
func NewBase7(base10Value int) Base7Radix { return Base7Radix{NewRadix(base10Value, 7)} }

// Base7FromArray — 从 [八度数, 音级索引] 创建。
func Base7FromArray(array []int) (Base7Radix, error) {
	if len(array) != 2 {
		return Base7Radix{}, ErrArrayLength
	}
	return NewBase7(array[0]*7 + array[1]), nil
}

// FirstDigit — 高位（八度数）。
func (base7Radix Base7Radix) FirstDigit() int {
	circle, _ := base7Radix.DigitPair()
	return circle
}

// LastDigit — 低位（音级索引）。
func (base7Radix Base7Radix) LastDigit() int {
	_, position := base7Radix.DigitPair()
	return position
}

// Base10 — 原始十进制值。
func (base7Radix Base7Radix) Base10() int { return base7Radix.base10Value }

// Add — 加法（保持七进制语义）。
func (base7Radix Base7Radix) Add(num int) Base7Radix {
	return NewBase7(base7Radix.base10Value + num)
}

// GetGap — 差值。
func (base7Radix Base7Radix) GetGap(otherRadix Base7Radix) int {
	return otherRadix.base10Value - base7Radix.base10Value
}

// ==================== 十二进制 ====================

// Base12Radix — 十二进制数（半音位置计算，12 个半音）。
type Base12Radix struct{ Radix }

// NewBase12 — 十进制值。
func NewBase12(base10Value int) Base12Radix { return Base12Radix{NewRadix(base10Value, 12)} }

// Base12FromArray — 从 [八度数, 半音位置] 创建。
func Base12FromArray(array []int) (Base12Radix, error) {
	if len(array) != 2 {
		return Base12Radix{}, ErrArrayLength
	}
	return NewBase12(array[0]*12 + array[1]), nil
}

// FirstDigit — 高位（八度数）。
func (base12Radix Base12Radix) FirstDigit() int {
	circle, _ := base12Radix.DigitPair()
	return circle
}

// LastDigit — 低位（半音位置）。
func (base12Radix Base12Radix) LastDigit() int {
	_, position := base12Radix.DigitPair()
	return position
}

// Base10 — 原始十进制值。
func (base12Radix Base12Radix) Base10() int { return base12Radix.base10Value }

// Add — 加法（保持十二进制语义）。
func (base12Radix Base12Radix) Add(num int) Base12Radix {
	return NewBase12(base12Radix.base10Value + num)
}

// GetGap — 差值。
func (base12Radix Base12Radix) GetGap(otherRadix Base12Radix) int {
	return otherRadix.base10Value - base12Radix.base10Value
}

// ==================== 音级进制 ====================

// StepRadix — 音级进制（基于七进制），支持字母或索引构造。
type StepRadix struct{ Base7Radix }

// NewStepRadixNum — 从十进制值创建。
func NewStepRadixNum(base10Value int) StepRadix {
	return StepRadix{NewBase7(base10Value)}
}

// NewStepRadixStep — 从音名字母创建。
func NewStepRadixStep(step string) (StepRadix, error) {
	stepId, err := GetIndexByStep(step)
	if err != nil {
		return StepRadix{}, err
	}
	return NewStepRadixNum(stepId), nil
}

// StepRadixFromArrayStep — 从 [八度数, 音名] 创建。
func StepRadixFromArrayStep(octave int, step string) (StepRadix, error) {
	stepId, err := GetIndexByStep(step)
	if err != nil {
		return StepRadix{}, errors.New("Invalid step name.")
	}
	return NewStepRadixNum(octave*7 + stepId), nil
}

// StepRadixFromArrayIndex — 从 [八度数, 音级索引] 创建。
func StepRadixFromArrayIndex(octave, stepId int) StepRadix {
	return NewStepRadixNum(octave*7 + stepId)
}

// Step — 音名（C, D, E...）。
func (stepRadix StepRadix) Step() string {
	_, position := stepRadix.DigitPair()
	return GetStepByIndex(position)
}

// Octave — 八度数。
func (stepRadix StepRadix) Octave() int {
	circle, _ := stepRadix.DigitPair()
	return circle
}

// StepId — 音级索引（0-6）。
func (stepRadix StepRadix) StepId() int {
	_, position := stepRadix.DigitPair()
	return position
}

// Base10 — 原始十进制值。
func (stepRadix StepRadix) Base10() int { return stepRadix.base10Value }

// Add — 加法。
func (stepRadix StepRadix) Add(num int) StepRadix {
	return NewStepRadixNum(stepRadix.base10Value + num)
}

// GetGap — 差值。
func (stepRadix StepRadix) GetGap(otherRadix StepRadix) int {
	return otherRadix.base10Value - stepRadix.base10Value
}

// GetIntervalGap — 到另一音级的音程（度数从 1 起）。
func (stepRadix StepRadix) GetIntervalGap(otherRadix StepRadix) IntervalRadix {
	intervalRadix, _ := NewIntervalRadix(1 + otherRadix.base10Value - stepRadix.base10Value)
	return intervalRadix
}

// ==================== 音程进制 ====================

// IntervalRadix — 音程进制：音程数从 1 起，内部减 1 转从 0 起。
type IntervalRadix struct{ innerRadix Base7Radix }

// NewIntervalRadix — 音程数（≥1）。
func NewIntervalRadix(intervalNum int) (IntervalRadix, error) {
	if intervalNum < 1 {
		return IntervalRadix{}, ErrIntervalNumber
	}
	return IntervalRadix{NewBase7(intervalNum - 1)}, nil
}

// Base10 — 音程数（从 1 起，即原始输入值）。
func (intervalRadix IntervalRadix) Base10() int { return intervalRadix.innerRadix.Base10() + 1 }

// DigitPair — [八度数, 八度内音程数（1-7）]。
func (intervalRadix IntervalRadix) DigitPair() (octave, withinOctave int) {
	circle, position := intervalRadix.innerRadix.DigitPair()
	return circle, position + 1
}

// Octave — 八度数。
func (intervalRadix IntervalRadix) Octave() int {
	circle, _ := intervalRadix.DigitPair()
	return circle
}

// IntervalNum — 音程数。
func (intervalRadix IntervalRadix) IntervalNum() int { return intervalRadix.Base10() }

// IntervalNumWithinOctave — 八度内音程数（1-7）。
func (intervalRadix IntervalRadix) IntervalNumWithinOctave() int {
	_, position := intervalRadix.DigitPair()
	return position
}

// ==================== 音阶进制 ====================

// ScaleRadix — 音阶进制：音阶级数从 1 起，内部减 1 转从 0 起。
type ScaleRadix struct{ innerRadix Base7Radix }

// NewScaleRadix — 音阶级数（≥1）。
func NewScaleRadix(scaleDegreeNum int) (ScaleRadix, error) {
	if scaleDegreeNum < 1 {
		return ScaleRadix{}, ErrScaleDegreeNumber
	}
	return ScaleRadix{NewBase7(scaleDegreeNum - 1)}, nil
}

// Base10 — 总音阶级数（即原始输入值）。
func (scaleRadix ScaleRadix) Base10() int { return scaleRadix.innerRadix.Base10() + 1 }

// DigitPair — [八度数, 八度内级数（1-7）]。
func (scaleRadix ScaleRadix) DigitPair() (octave, scaleDegree int) {
	circle, position := scaleRadix.innerRadix.DigitPair()
	return circle, position + 1
}

// Octave — 八度数。
func (scaleRadix ScaleRadix) Octave() int {
	circle, _ := scaleRadix.DigitPair()
	return circle
}

// TotalScaleDegrees — 总音阶级数。
func (scaleRadix ScaleRadix) TotalScaleDegrees() int { return scaleRadix.Base10() }

// ScaleDegree — 八度内级数（1-7）。
func (scaleRadix ScaleRadix) ScaleDegree() int {
	_, position := scaleRadix.DigitPair()
	return position
}

// Add — 加法。
func (scaleRadix ScaleRadix) Add(num int) ScaleRadix {
	nextScaleRadix, _ := NewScaleRadix(scaleRadix.TotalScaleDegrees() + num)
	return nextScaleRadix
}

// ==================== 半音进制 ====================

// SemitoneRadix — 半音位置十二进制分解（mtkit 对照2）：
// semitone 26 → octave 2, location 2（C2 + 2 = D）。
type SemitoneRadix struct{ Base12Radix }

// NewSemitoneRadix — 绝对半音位置。
func NewSemitoneRadix(semitone int) SemitoneRadix {
	return SemitoneRadix{NewBase12(semitone)}
}

// Location — 八度内键位（0-11，pianoKeyId 语义）。
func (semitoneRadix SemitoneRadix) Location() int { return semitoneRadix.LastDigit() }

// Octave — 八度数。
func (semitoneRadix SemitoneRadix) Octave() int { return semitoneRadix.FirstDigit() }
