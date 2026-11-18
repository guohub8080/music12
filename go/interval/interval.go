// Package interval — 音程（type + num → 半音距离 / 等音程 / 度数换算）。
//
// 数据驱动：39 行音程表（static-data/intervals）是唯一事实源，
// 构造时按 (type, 八度内度数) 命中一行，派生字段全部来自表，零重复逻辑。
// 度数用七进制拆位：logicOctaveGap = (num-1)/7，numWithinOctave = (num-1)%7+1。
package interval

import (
	"errors"
	"strconv"

	data "github.com/guohub8080/music12/go/v5/data"
)

// 错误定义（与 TS IntervalError 语义一一对应）
var (
	ErrIntervalNumber   = errors.New("interval: number cannot be zero or negative")
	ErrIntervalMismatch = errors.New("interval: type does not match interval number (e.g. maj1)")
	ErrIntervalBeyond   = errors.New("interval: beyond limit (min: dim-, max: aug+)")
	ErrDiminishedFirst  = errors.New("interval: cannot calculate diminished 1st or double diminished 1st")
	ErrDoubleDimSecond  = errors.New("interval: cannot calculate double diminished 2nd")
	ErrParallelNoMatch  = errors.New("interval: parallel notes but no matching interval found")
	ErrNoInterval4Notes = errors.New("interval: no interval found for the given notes")
)

// Interval — 音程实例。Num 为完整度数；*WithinOctave 系列为八度内拆位。
type Interval struct {
	Type                    string
	Num                     int
	NumWithinOctave         int
	CnPrefix                string
	IsNatural               bool
	SemitoneClockPosition   int
	SemitoneGap             int
	SemitoneGapWithinOctave int
	LogicOctaveGap          int
	FactOctaveGap           int
}

// NewInterval — 构造音程（TS: new Interval(type, num)）。
func NewInterval(intervalType string, intervalNum int) (*Interval, error) {
	if intervalNum <= 0 {
		return nil, ErrIntervalNumber
	}
	logicOctave := (intervalNum - 1) / 7
	within := (intervalNum-1)%7 + 1
	for intervalIndex := range data.Intervals {
		row := &data.Intervals[intervalIndex]
		if row.Type == intervalType && row.Num == within {
			return &Interval{
				Type:                    intervalType,
				Num:                     intervalNum,
				NumWithinOctave:         row.Num,
				CnPrefix:                row.CnPrefix,
				IsNatural:               row.IsNatural,
				SemitoneClockPosition:   row.SemitoneClockPosition,
				SemitoneGap:             row.SemitoneGap + logicOctave*12,
				SemitoneGapWithinOctave: row.SemitoneGap,
				LogicOctaveGap:          logicOctave,
				FactOctaveGap:           row.OctaveGap + logicOctave,
			}, nil
		}
	}
	return nil, ErrIntervalMismatch
}

// SimpleDescription — 如 "纯一度"、"大九度"。
func (interval *Interval) SimpleDescription() string {
	return interval.CnPrefix + ChineseNumber(interval.Num) + "度"
}

// ChineseNumber — 简体中文数字（1-99；区间外退回阿拉伯数字，音程度数实际用不到）。
func ChineseNumber(number int) string {
	if number < 1 || number > 99 {
		return strconv.Itoa(number)
	}
	digits := [...]string{"", "一", "二", "三", "四", "五", "六", "七", "八", "九"}
	if number < 10 {
		return digits[number]
	}
	tens, ones := number/10, number%10
	head := ""
	if tens > 1 {
		head = digits[tens]
	}
	if ones == 0 {
		return head + "十"
	}
	return head + "十" + digits[ones]
}
