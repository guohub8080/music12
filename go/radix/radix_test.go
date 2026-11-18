package radix

import "testing"

// 镜像 test/unit/radix.test.ts 全量向量。

func expectPair(t *testing.T, name string, gotOctave, gotPosition, wantOctave, wantPosition int) {
	t.Helper()
	if gotOctave != wantOctave || gotPosition != wantPosition {
		t.Errorf("%s: got [%d,%d] want [%d,%d]", name, gotOctave, gotPosition, wantOctave, wantPosition)
	}
}

func TestBase7Vectors(t *testing.T) {
	expectPair(t, "b7(0)", NewBase7(0).FirstDigit(), NewBase7(0).LastDigit(), 0, 0)
	expectPair(t, "b7(1)", NewBase7(1).FirstDigit(), NewBase7(1).LastDigit(), 0, 1)
	expectPair(t, "b7(6)", NewBase7(6).FirstDigit(), NewBase7(6).LastDigit(), 0, 6)
	expectPair(t, "b7(7)", NewBase7(7).FirstDigit(), NewBase7(7).LastDigit(), 1, 0)
	expectPair(t, "b7(13)", NewBase7(13).FirstDigit(), NewBase7(13).LastDigit(), 1, 6)
	expectPair(t, "b7(14)", NewBase7(14).FirstDigit(), NewBase7(14).LastDigit(), 2, 0)
	expectPair(t, "b7(20)", NewBase7(20).FirstDigit(), NewBase7(20).LastDigit(), 2, 6)

	base7Radix := NewBase7(0)
	expectPair(t, "add1", base7Radix.Add(1).FirstDigit(), base7Radix.Add(1).LastDigit(), 0, 1)
	expectPair(t, "add7", base7Radix.Add(7).FirstDigit(), base7Radix.Add(7).LastDigit(), 1, 0)
	expectPair(t, "add8", base7Radix.Add(8).FirstDigit(), base7Radix.Add(8).LastDigit(), 1, 1)

	// 负数：JSDoc 向量 -13 → [-2, 1]
	circle, position := NewRadix(-13, 7).DigitPair()
	expectPair(t, "neg13", circle, position, -2, 1)
}

func TestIntervalRadixVectors(t *testing.T) {
	intervalRadixOne, _ := NewIntervalRadix(1)
	expectPair(t, "iv1", intervalRadixOne.Octave(), intervalRadixOne.IntervalNumWithinOctave(), 0, 1)
	if intervalRadixOne.IntervalNum() != 1 || intervalRadixOne.Base10() != 1 {
		t.Errorf("iv1 num = %d", intervalRadixOne.IntervalNum())
	}
	intervalRadixSeven, _ := NewIntervalRadix(7)
	expectPair(t, "iv7", intervalRadixSeven.Octave(), intervalRadixSeven.IntervalNumWithinOctave(), 0, 7)
	intervalRadixEight, _ := NewIntervalRadix(8)
	expectPair(t, "iv8", intervalRadixEight.Octave(), intervalRadixEight.IntervalNumWithinOctave(), 1, 1)
	intervalRadixFifteen, _ := NewIntervalRadix(15)
	expectPair(t, "iv15", intervalRadixFifteen.Octave(), intervalRadixFifteen.IntervalNumWithinOctave(), 2, 1)
	intervalRadixTwentyTwo, _ := NewIntervalRadix(22)
	expectPair(t, "iv22", intervalRadixTwentyTwo.Octave(), intervalRadixTwentyTwo.IntervalNumWithinOctave(), 3, 1)
	if intervalRadixTwentyTwo.IntervalNum() != 22 {
		t.Errorf("iv22 num = %d", intervalRadixTwentyTwo.IntervalNum())
	}
	if _, err := NewIntervalRadix(0); err == nil {
		t.Error("iv0 should error")
	}
	if _, err := NewIntervalRadix(-1); err == nil {
		t.Error("iv-1 should error")
	}
}

func TestScaleRadixVectors(t *testing.T) {
	scaleRadixOne, _ := NewScaleRadix(1)
	expectPair(t, "sr1", scaleRadixOne.Octave(), scaleRadixOne.ScaleDegree(), 0, 1)
	scaleRadixSeven, _ := NewScaleRadix(7)
	expectPair(t, "sr7", scaleRadixSeven.Octave(), scaleRadixSeven.ScaleDegree(), 0, 7)
	scaleRadixEight, _ := NewScaleRadix(8)
	expectPair(t, "sr8", scaleRadixEight.Octave(), scaleRadixEight.ScaleDegree(), 1, 1)
	if scaleRadixEight.TotalScaleDegrees() != 8 {
		t.Errorf("sr8 total = %d", scaleRadixEight.TotalScaleDegrees())
	}
	scaleRadixFifteen, _ := NewScaleRadix(15)
	expectPair(t, "sr15", scaleRadixFifteen.Octave(), scaleRadixFifteen.ScaleDegree(), 2, 1)
	scaleRadixTwentyTwo, _ := NewScaleRadix(22)
	expectPair(t, "sr22", scaleRadixTwentyTwo.Octave(), scaleRadixTwentyTwo.ScaleDegree(), 3, 1)
	if scaleRadixTwentyTwo.TotalScaleDegrees() != 22 {
		t.Errorf("sr22 total = %d", scaleRadixTwentyTwo.TotalScaleDegrees())
	}

	nextOfSeven := scaleRadixSeven.Add(1)
	if nextOfSeven.ScaleDegree() != 1 || nextOfSeven.Octave() != 1 || nextOfSeven.TotalScaleDegrees() != 8 {
		t.Errorf("sr7+1 = [%d,%d,%d]", nextOfSeven.Octave(), nextOfSeven.ScaleDegree(), nextOfSeven.TotalScaleDegrees())
	}
	nextOfOne := scaleRadixOne.Add(7)
	if nextOfOne.ScaleDegree() != 1 || nextOfOne.Octave() != 1 {
		t.Errorf("sr1+7 = [%d,%d]", nextOfOne.Octave(), nextOfOne.ScaleDegree())
	}
	if _, err := NewScaleRadix(0); err == nil {
		t.Error("sr0 should error")
	}
	if _, err := NewScaleRadix(-1); err == nil {
		t.Error("sr-1 should error")
	}
}

func TestIntervalScaleParity(t *testing.T) {
	for intervalNum := 1; intervalNum <= 15; intervalNum++ {
		intervalRadix, _ := NewIntervalRadix(intervalNum)
		scaleRadix, _ := NewScaleRadix(intervalNum)
		intervalOctave, intervalWithin := intervalRadix.DigitPair()
		scaleOctave, scaleWithin := scaleRadix.DigitPair()
		if intervalOctave != scaleOctave || intervalWithin != scaleWithin {
			t.Errorf("i=%d: interval [%d,%d] != scale [%d,%d]", intervalNum, intervalOctave, intervalWithin, scaleOctave, scaleWithin)
		}
		if intervalRadix.Base10() != intervalNum || scaleRadix.Base10() != intervalNum {
			t.Errorf("i=%d: base10 mismatch", intervalNum)
		}
	}
}

func TestStepRadixVectors(t *testing.T) {
	// C4 = [4, C] → base10 28；step = octave*7 + stepId
	stepRadix, err := StepRadixFromArrayStep(4, "C")
	if err != nil {
		t.Fatal(err)
	}
	if stepRadix.Octave() != 4 || stepRadix.Step() != "C" || stepRadix.StepId() != 0 {
		t.Errorf("C4 = [%d,%s,%d]", stepRadix.Octave(), stepRadix.Step(), stepRadix.StepId())
	}
	// 索引构造
	stepRadixB3 := StepRadixFromArrayIndex(3, 6)
	if stepRadixB3.Step() != "B" || stepRadixB3.Octave() != 3 {
		t.Errorf("B3 = [%d,%s]", stepRadixB3.Octave(), stepRadixB3.Step())
	}
	// 字母构造 + 音程差：C→G 在同八度 = 5 度
	stepRadixC, _ := NewStepRadixStep("C")
	stepRadixG, _ := NewStepRadixStep("G")
	intervalRadix := stepRadixC.GetIntervalGap(stepRadixG)
	if intervalRadix.IntervalNum() != 5 {
		t.Errorf("C→G interval = %d want 5", intervalRadix.IntervalNum())
	}
	// C4→D5 = 9 度
	stepRadixC4 := StepRadixFromArrayIndex(4, 0)
	stepRadixD5 := StepRadixFromArrayIndex(5, 1)
	intervalRadixNine := stepRadixC4.GetIntervalGap(stepRadixD5)
	if intervalRadixNine.IntervalNum() != 9 || intervalRadixNine.Octave() != 1 {
		t.Errorf("C4→D5 = %d oct %d", intervalRadixNine.IntervalNum(), intervalRadixNine.Octave())
	}
	// 无效字母
	if _, err := NewStepRadixStep("H"); err == nil {
		t.Error("step H should error")
	}
	if _, err := StepRadixFromArrayStep(4, "X"); err == nil || err.Error() != "Invalid step name." {
		t.Errorf("fromArray X err = %v", err)
	}
	// add 跨八度
	stepRadixE4 := StepRadixFromArrayIndex(4, 2) // E4
	stepRadixE5 := stepRadixE4.Add(7)
	if stepRadixE5.Step() != "E" || stepRadixE5.Octave() != 5 {
		t.Errorf("E4+7 = [%d,%s]", stepRadixE5.Octave(), stepRadixE5.Step())
	}
}

func TestSemitoneRadixVectors(t *testing.T) {
	// JSDoc：semitone 26 → octave 2, location 2（C2 + 2 = D）
	semitoneRadix := NewSemitoneRadix(26)
	if semitoneRadix.Octave() != 2 || semitoneRadix.Location() != 2 {
		t.Errorf("st26 = [%d,%d]", semitoneRadix.Octave(), semitoneRadix.Location())
	}
	// 边界：12 → [1,0]；11 → [0,11]；0 → [0,0]
	if octave, location := NewSemitoneRadix(12).Octave(), NewSemitoneRadix(12).Location(); octave != 1 || location != 0 {
		t.Errorf("st12 = [%d,%d]", octave, location)
	}
	if octave, location := NewSemitoneRadix(11).Octave(), NewSemitoneRadix(11).Location(); octave != 0 || location != 11 {
		t.Errorf("st11 = [%d,%d]", octave, location)
	}
	if octave, location := NewSemitoneRadix(0).Octave(), NewSemitoneRadix(0).Location(); octave != 0 || location != 0 {
		t.Errorf("st0 = [%d,%d]", octave, location)
	}
}

func TestFromArrayErrors(t *testing.T) {
	if _, err := RadixFromArray([]int{1}, 7); err == nil || err != ErrArrayLength {
		t.Errorf("RadixFromArray len1 err = %v", err)
	}
	if _, err := Base7FromArray([]int{1, 2, 3}); err == nil {
		t.Error("Base7FromArray len3 should error")
	}
	if _, err := Base12FromArray([]int{}); err == nil {
		t.Error("Base12FromArray len0 should error")
	}
	// 正常构造 round-trip
	base12Radix, err := Base12FromArray([]int{1, 5})
	if err != nil || base12Radix.Base10() != 17 {
		t.Errorf("Base12FromArray [1,5] = %d err %v", base12Radix.Base10(), err)
	}
	base7Radix, err := Base7FromArray([]int{2, 3})
	if err != nil || base7Radix.Base10() != 17 {
		t.Errorf("Base7FromArray [2,3] = %d err %v", base7Radix.Base10(), err)
	}
}
