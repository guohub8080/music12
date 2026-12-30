// Package data — music12 移植数据层（由 ts-dev/port/generatePortData.ts 生成，v6.0）。
// 零第三方依赖：所有烘焙表以原生代码形态嵌入，零实例巨表。
package data

// NoteData — 钢琴键拼法表（35 条：7 自然 + 14 常用升降 + 14 重升降）
type NoteData struct {
	ArtName        string
	Step           string
	Alter          int
	Semitone       int
	StepId         int
	FifthValue     int
	PianoKeyId     int
	PianoKeySymbol string
	IsNormal       bool
	IsBlack        bool
	MathName       string
}

// IntervalData — 音程表（39 条）
type IntervalData struct {
	Type                  string
	Num                   int
	CnPrefix              string
	IsNatural             bool
	Alter                 int
	SemitoneGap           int
	SemitoneClockPosition int
	OctaveGap             int
}

// IntervalRef — 音程引用槽位；Type=="" 且 Num==0 表示缺度（五声/六声等）
type IntervalRef struct {
	Type string
	Num  int
}

// DegreeAlter — scoreDisplay 对象形态的「度→alterations」（1 或 2 个变音）
type DegreeAlter struct {
	Degree int
	Alters []int
}

// ScoreDisplay — string（普通符号）或 Degrees（按度分组，如 split-third 的 3:[-1,0]）
type ScoreDisplay struct {
	IsObject bool
	Text     string
	Degrees  []DegreeAlter
}

// TransformKV — 变换原子（omit/add/sharp/flat）；值统一为度数列表
type TransformKV struct {
	Key   string
	Value []int
}

// ChordFormulaData — 第一层和弦公式（97 条，含 18 骨架双射字段与 BaseKeyMask）
type ChordFormulaData struct {
	Id               string
	SkeletonId       string
	TriadSkeletonId  string
	IsSkeleton       bool
	Decorations      map[int]string
	CnName           string
	Name             string
	ScoreDisplay     string
	IntervalList     []IntervalRef
	Tags             []string
	SemitonesList    []int
	BaseKeyMask      uint16
	NotesNum         int
	DegreeToInterval map[int]string
}

// ScaleModeData — 第一层 45 个唯一客观调式半音模板（1–7 度 7 槽对齐）
// DegreeSemitones 槽为 -1 表示缺度（五声/六声），有效值 0..11；DegreeAlterations 缺度槽置 0。
type ScaleModeData struct {
	Id                string
	CnName            string
	TonicQuality      string
	DegreeIntervals   [7]IntervalRef
	DegreeSemitones   [7]int
	Semitones         []int
	NotesNum          int
	BaseKeyMask       uint16
	DegreeAlterations [7]int
	Forte             string
	Tags              []string
	ProfileIds        []string
}

// ScaleDegreeRole — 六种纯客观定性音级角色（spec/05 §8.2）
type ScaleDegreeRole string

const (
	RoleTonic          ScaleDegreeRole = "tonic"
	RoleCharacteristic ScaleDegreeRole = "characteristic"
	RoleLeading        ScaleDegreeRole = "leading"
	RolePillar         ScaleDegreeRole = "pillar"
	RoleNormal         ScaleDegreeRole = "normal"
	RolePassing        ScaleDegreeRole = "passing"
)

// ScaleDegreeProfileData — 单音级文化与半音倾向档案
type ScaleDegreeProfileData struct {
	Degree     int
	Role       ScaleDegreeRole
	Label      string
	TendencyTo int // 0 表示无倾向目标；有效目标为 1..7
}

// ScaleProfileData — 63 张 1:N 文化与音级角色档案卡
type ScaleProfileData struct {
	ProfileId        string
	CanonicalModeId  string
	CnName           string
	System           string
	Description      string
	AscendingModeId  string
	DescendingModeId string
	Degrees          []ScaleDegreeProfileData
}

// SpecialSetData — special-set 实体（117 条）
type SpecialSetData struct {
	Id           string
	Forte        string
	CnName       string
	Name         string
	ScoreDisplay ScoreDisplay
	Offsets      []int
	Tags         []string
}

// FifthData — 五度圈调号裁决（42 条）
type FifthData struct {
	RawNoteStep           string
	RawNoteAlter          int
	Mode                  string
	ActualNoteStep        string
	ActualNoteAlter       int
	IsTonicReplaced       bool
	IsTonicNormal         bool
	IsDoubleAlterIncluded bool
	RawStaveAlters        int
	CircleId              int
}

// HashEntry — findChord 哈希表条目（v6.0 根音字段统一为 RootPianoKeyId / RootPianoKeySymbol）
type HashEntry struct {
	RootPianoKeyId     int
	RootPianoKeySymbol string
	FormulaId          string
	ScoreDisplay       ScoreDisplay
	Transform          []TransformKV
	Cost               float64
	Tier               int
	IsChordFormula     bool
	CnName             string
}

// MaskedChordEntries — 12 位掩码（bit i = pianoKeyId i）→ 条目列表（烘焙序）
type MaskedChordEntries struct {
	Mask    uint16
	Entries []HashEntry
}

// ScaleHashEntry — 精简版 findByScaleHash 条目（纯第二层身份索引，126 键集 / 540 唯一读法）
type ScaleHashEntry struct {
	RootPianoKeyId     int
	RootPianoKeySymbol string
	ScaleModeId        string
}

// MaskedScaleEntries — 12 位掩码 → 调式读法列表
type MaskedScaleEntries struct {
	Mask    uint16
	Entries []ScaleHashEntry
}

// PcsetNameEntry — prime form（字典序逗号键）→ 集合论命名
type PcsetNameEntry struct {
	Forte       string
	CnName      string
	Name        string
	Description string
	Tags        []string
}
