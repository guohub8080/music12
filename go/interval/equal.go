package interval

import "github.com/guohub8080/music12/go/v5/data"

// EqualOptions — 等音程过滤选项（零值 = 全保留，与 TS defaultTo false 对齐）。
type EqualOptions struct {
	IsSelfTypeExcluded     bool // 排除与自身类型相同的音程
	IsAugDimExcluded       bool // 排除增/减音程
	IsDoubleAugDimExcluded bool // 排除倍增/倍减音程
}

// EqualIntervals — 所有与当前音程半音数相同的其他音程（等音程）。
// 例：EqualIntervals(aug4) = [aug+3, aug4, dim5, dim-6]（表序）。
func (interval *Interval) EqualIntervals(o EqualOptions) ([]*Interval, error) {
	if interval.Num < 1 {
		return nil, ErrIntervalNumber
	}
	// 极特殊音程：减一度 / 倍减一度 / 倍减二度理论上存在但无意义
	if interval.Num == 1 && (interval.SemitoneClockPosition == 10 || interval.SemitoneClockPosition == 11) {
		return nil, ErrDiminishedFirst
	}
	if interval.Num == 2 && interval.SemitoneClockPosition == 11 {
		return nil, ErrDoubleDimSecond
	}

	// 纯一度特殊处理：等音程只有减二度
	if interval.Num == 1 && interval.SemitoneClockPosition == 0 {
		var res []*Interval
		if !o.IsSelfTypeExcluded {
			p1, err := NewInterval("p", 1)
			if err != nil {
				return nil, err
			}
			res = append(res, p1)
		}
		if !o.IsAugDimExcluded {
			d2, err := NewInterval("dim", 2)
			if err != nil {
				return nil, err
			}
			res = append(res, d2)
		}
		return res, nil
	}

	res := []*Interval{}
	for idx := range data.Intervals {
		row := &data.Intervals[idx]
		if row.SemitoneClockPosition != interval.SemitoneClockPosition {
			continue
		}
		if o.IsSelfTypeExcluded && row.Type == interval.Type {
			continue
		}
		if o.IsAugDimExcluded && (row.Type == "aug" || row.Type == "dim") {
			continue
		}
		if o.IsDoubleAugDimExcluded && (row.Type == "aug+" || row.Type == "dim-") {
			continue
		}
		// 实际度数 = 表内度数 + 7 × (当前八度跨度 - 表行八度跨度)
		num := row.Num + 7*(interval.FactOctaveGap-row.OctaveGap)
		if num <= 0 {
			continue
		}
		iv, err := NewInterval(row.Type, num)
		if err != nil {
			return nil, err
		}
		res = append(res, iv)
	}
	return res, nil
}
