// Package data — music12 移植数据层（由 ts-dev/port/generatePortData.ts 生成）。
// 零第三方依赖：所有烘焙表以原生代码形态嵌入。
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

// IntervalRef — intervalList 槽位；Type=="" 且 Num==0 表示缺度（五声等）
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

// TransformKV — 变换原子（omit/add/sus…）；值统一为度数列表
type TransformKV struct {
	Key   string
	Value []int
}

// ChordFormulaData — 和弦公式（97 条）
type ChordFormulaData struct {
	Id               string
	CnName           string
	Name             string
	ScoreDisplay     string
	IntervalList     []IntervalRef
	Tags             []string
	SemitonesList    []int
	NotesNum         int
	DegreeToInterval map[int]string
}

// ScaleModeData — 调式（63 条）
type ScaleModeData struct {
	Id                string
	Type              string
	CnName            string
	Forte             string
	SameShapeAs       string
	IntervalList      []IntervalRef
	SemitonesList     []int
	DegreeAlterations []int
	Tags              []string
}

// SpecialSetData — special-set 实体（117 条，含 aug6 三兄弟）
type SpecialSetData struct {
	Id           string
	Forte        string
	CnName       string
	Name         string
	ScoreDisplay ScoreDisplay
	Offsets      []int
	Tags         []string
}

// ScaleDegreeSpelling — 拼写行音位（缺度用 IsNull）
type ScaleDegreeSpelling struct {
	Step   string
	Alter  int
	IsNull bool
}

// ScaleSpellingRow — 烘焙拼写行（≥3 重升降已在生成期排除）
type ScaleSpellingRow struct {
	TonicStep         string
	TonicAlter        int
	IsTonicNormal     bool
	IsTonicEnharmonic bool
	AlterNoteCount    int
	AlterSum          int
	NotesMap          [7]ScaleDegreeSpelling // 度数 1-7
}

// ScaleInstance — 调式实例（756 条 = 63 调式 × 12 主音）
type ScaleInstance struct {
	PianoKeyIdRoot     int
	ModeIdx            int // ScaleModes 下标
	PianoKeyIds        []int
	PianoKeyIdsSorted  []int
	DegreeToPianoKeyId [7]int  // 度数 1-7（下标 d-1），-1=缺度
	PianoKeyIdToDegree [12]int // 键 0-11，-1=不在调内
	DegreeAlterations  [7]int  // 槽 0 未用，度数 1-7，-1=缺度 null
	Scales             []ScaleSpellingRow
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

// HashEntry — findChord 哈希表条目（键集 → 一条读法）
type HashEntry struct {
	PianoKeyIdRoot     int
	PianoKeySymbolRoot string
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

// SpellingNote — 调式拼法中的单音
// Spelling — 等音拼法层（输出层信息，输入永远走 pianoKeyId）
type SpellingNote struct {
	Step  string
	Alter int
}

type Spelling struct {
	RootStep            string
	RootAlter           int
	Notes               []SpellingNote
	KeySignature        int
	Accidentals         []AlterCount
	IsTheoretical       bool
	HasEnharmonicRoot   bool
	EnharmonicRootStep  string
	EnharmonicRootAlter int
}

// AlterCount — 调号中某音级步的升降数量（如 ♯4 调 → F:+1）
type AlterCount struct {
	Step  string
	Count int
}

// ScaleHashEntry — findByScaleHash 条目
type ScaleHashEntry struct {
	RootPianoKeyId     int
	RootPianoKeySymbol string
	ScaleModeId        string
	CnName             string
	Type               string
	Forte              string
	Tags               []string
	AliasModeIds       []string
	PianoKeyIds        []int
	PianoKeyIdToDegree map[int]int
	DegreeAlterations  map[int]int
	Spellings          []Spelling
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

// NearestChordData — findPcset 最近邻扫描的单个实例（97 公式 × 12 根音，公式序×根序）
type NearestChordData struct {
	FormulaId  string
	Root       int
	SortedIds  []int
	PkToDegree map[int]int
}
