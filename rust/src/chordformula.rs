//! 和弦公式查询与 18 原子骨架双射分解（对齐 typescript/ChordFormula/ + spec/04 §1, §5）。

use std::collections::{BTreeMap, HashMap};
use std::fmt;
use std::str::FromStr;
use std::sync::OnceLock;

use crate::data::CHORD_FORMULAS;
use crate::data::types::{ChordFormulaData, IntervalRef};
use crate::error::Music12Error;

/// 和弦支持的所有度数（2..=13 固定升序）。
pub const CHORD_DEGREES: [u8; 9] = [2, 3, 4, 5, 6, 7, 9, 11, 13];

/// 6 个三音/挂留根基骨架（spec/04 §1.1）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum TriadSkeletonId {
    Maj3,
    Min3,
    Dim3,
    Aug3,
    Sus2,
    Sus4,
}

/// 全部 6 个三音/挂留根基骨架常量列表。
pub const TRIAD_SKELETON_IDS: [TriadSkeletonId; 6] = [
    TriadSkeletonId::Maj3,
    TriadSkeletonId::Min3,
    TriadSkeletonId::Dim3,
    TriadSkeletonId::Aug3,
    TriadSkeletonId::Sus2,
    TriadSkeletonId::Sus4,
];

impl TriadSkeletonId {
    pub fn as_str(self) -> &'static str {
        match self {
            TriadSkeletonId::Maj3 => "maj3",
            TriadSkeletonId::Min3 => "min3",
            TriadSkeletonId::Dim3 => "dim3",
            TriadSkeletonId::Aug3 => "aug3",
            TriadSkeletonId::Sus2 => "sus2",
            TriadSkeletonId::Sus4 => "sus4",
        }
    }

    pub fn parse(s: &str) -> Option<TriadSkeletonId> {
        match s {
            "maj3" => Some(TriadSkeletonId::Maj3),
            "min3" => Some(TriadSkeletonId::Min3),
            "dim3" => Some(TriadSkeletonId::Dim3),
            "aug3" => Some(TriadSkeletonId::Aug3),
            "sus2" => Some(TriadSkeletonId::Sus2),
            "sus4" => Some(TriadSkeletonId::Sus4),
            _ => None,
        }
    }

    pub fn to_skeleton_id(self) -> SkeletonId {
        match self {
            TriadSkeletonId::Maj3 => SkeletonId::Maj3,
            TriadSkeletonId::Min3 => SkeletonId::Min3,
            TriadSkeletonId::Dim3 => SkeletonId::Dim3,
            TriadSkeletonId::Aug3 => SkeletonId::Aug3,
            TriadSkeletonId::Sus2 => SkeletonId::Sus2,
            TriadSkeletonId::Sus4 => SkeletonId::Sus4,
        }
    }
}

impl fmt::Display for TriadSkeletonId {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.as_str())
    }
}

impl FromStr for TriadSkeletonId {
    type Err = Music12Error;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        Self::parse(s).ok_or_else(|| {
            Music12Error::InvalidInput(format!(
                "Invalid triad skeletonId {:?}: must be one of the 6 triad skeletons.",
                s
            ))
        })
    }
}

/// 18 个原子功能骨架（spec/04 §1.1）：6 三音/挂留 + 2 四音六度 + 6 四音七度 + 4 挂留七度。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum SkeletonId {
    Maj3,
    Min3,
    Dim3,
    Aug3,
    Sus2,
    Sus4,
    Maj6,
    Min6,
    Maj7,
    Dom7,
    Min7,
    HalfDim7,
    Dim7,
    MinMaj7,
    Dom7Sus2,
    Dom7Sus4,
    Maj7Sus2,
    Maj7Sus4,
}

/// 全部 18 个原子功能骨架常量列表（与 TS `SKELETON_IDS` 顺序一致）。
pub const SKELETON_IDS: [SkeletonId; 18] = [
    SkeletonId::Maj3,
    SkeletonId::Min3,
    SkeletonId::Dim3,
    SkeletonId::Aug3,
    SkeletonId::Sus2,
    SkeletonId::Sus4,
    SkeletonId::Maj6,
    SkeletonId::Min6,
    SkeletonId::Maj7,
    SkeletonId::Dom7,
    SkeletonId::Min7,
    SkeletonId::HalfDim7,
    SkeletonId::Dim7,
    SkeletonId::MinMaj7,
    SkeletonId::Dom7Sus2,
    SkeletonId::Dom7Sus4,
    SkeletonId::Maj7Sus2,
    SkeletonId::Maj7Sus4,
];

impl SkeletonId {
    pub fn as_str(self) -> &'static str {
        match self {
            SkeletonId::Maj3 => "maj3",
            SkeletonId::Min3 => "min3",
            SkeletonId::Dim3 => "dim3",
            SkeletonId::Aug3 => "aug3",
            SkeletonId::Sus2 => "sus2",
            SkeletonId::Sus4 => "sus4",
            SkeletonId::Maj6 => "maj6",
            SkeletonId::Min6 => "min6",
            SkeletonId::Maj7 => "maj7",
            SkeletonId::Dom7 => "dom7",
            SkeletonId::Min7 => "min7",
            SkeletonId::HalfDim7 => "halfdim7",
            SkeletonId::Dim7 => "dim7",
            SkeletonId::MinMaj7 => "minmaj7",
            SkeletonId::Dom7Sus2 => "dom7sus2",
            SkeletonId::Dom7Sus4 => "dom7sus4",
            SkeletonId::Maj7Sus2 => "maj7sus2",
            SkeletonId::Maj7Sus4 => "maj7sus4",
        }
    }

    pub fn parse(s: &str) -> Option<SkeletonId> {
        match s {
            "maj3" => Some(SkeletonId::Maj3),
            "min3" => Some(SkeletonId::Min3),
            "dim3" => Some(SkeletonId::Dim3),
            "aug3" => Some(SkeletonId::Aug3),
            "sus2" => Some(SkeletonId::Sus2),
            "sus4" => Some(SkeletonId::Sus4),
            "maj6" => Some(SkeletonId::Maj6),
            "min6" => Some(SkeletonId::Min6),
            "maj7" => Some(SkeletonId::Maj7),
            "dom7" => Some(SkeletonId::Dom7),
            "min7" => Some(SkeletonId::Min7),
            "halfdim7" => Some(SkeletonId::HalfDim7),
            "dim7" => Some(SkeletonId::Dim7),
            "minmaj7" => Some(SkeletonId::MinMaj7),
            "dom7sus2" => Some(SkeletonId::Dom7Sus2),
            "dom7sus4" => Some(SkeletonId::Dom7Sus4),
            "maj7sus2" => Some(SkeletonId::Maj7Sus2),
            "maj7sus4" => Some(SkeletonId::Maj7Sus4),
            _ => None,
        }
    }

    /// 18 功能骨架 → 6 三音/挂留根基骨架。
    pub fn triad_skeleton_id(self) -> TriadSkeletonId {
        match self {
            SkeletonId::Maj3 | SkeletonId::Maj6 | SkeletonId::Maj7 | SkeletonId::Dom7 => {
                TriadSkeletonId::Maj3
            }
            SkeletonId::Min3 | SkeletonId::Min6 | SkeletonId::Min7 | SkeletonId::MinMaj7 => {
                TriadSkeletonId::Min3
            }
            SkeletonId::Dim3 | SkeletonId::HalfDim7 | SkeletonId::Dim7 => TriadSkeletonId::Dim3,
            SkeletonId::Aug3 => TriadSkeletonId::Aug3,
            SkeletonId::Sus2 | SkeletonId::Dom7Sus2 | SkeletonId::Maj7Sus2 => TriadSkeletonId::Sus2,
            SkeletonId::Sus4 | SkeletonId::Dom7Sus4 | SkeletonId::Maj7Sus4 => TriadSkeletonId::Sus4,
        }
    }

    /// 是否属于 6 个纯三音/挂留根基骨架。
    pub fn is_triad(self) -> bool {
        matches!(
            self,
            SkeletonId::Maj3
                | SkeletonId::Min3
                | SkeletonId::Dim3
                | SkeletonId::Aug3
                | SkeletonId::Sus2
                | SkeletonId::Sus4
        )
    }

    /// 骨架固有度数→音程映射。
    pub fn degree_map(self) -> &'static [(u8, &'static str)] {
        match self {
            SkeletonId::Maj3 => &[(3, "maj"), (5, "p")],
            SkeletonId::Min3 => &[(3, "min"), (5, "p")],
            SkeletonId::Dim3 => &[(3, "min"), (5, "dim")],
            SkeletonId::Aug3 => &[(3, "maj"), (5, "aug")],
            SkeletonId::Sus2 => &[(2, "maj"), (5, "p")],
            SkeletonId::Sus4 => &[(4, "p"), (5, "p")],
            SkeletonId::Maj6 => &[(3, "maj"), (5, "p"), (6, "maj")],
            SkeletonId::Min6 => &[(3, "min"), (5, "p"), (6, "maj")],
            SkeletonId::Maj7 => &[(3, "maj"), (5, "p"), (7, "maj")],
            SkeletonId::Dom7 => &[(3, "maj"), (5, "p"), (7, "min")],
            SkeletonId::Min7 => &[(3, "min"), (5, "p"), (7, "min")],
            SkeletonId::HalfDim7 => &[(3, "min"), (5, "dim"), (7, "min")],
            SkeletonId::Dim7 => &[(3, "min"), (5, "dim"), (7, "dim")],
            SkeletonId::MinMaj7 => &[(3, "min"), (5, "p"), (7, "maj")],
            SkeletonId::Dom7Sus2 => &[(2, "maj"), (5, "p"), (7, "min")],
            SkeletonId::Dom7Sus4 => &[(4, "p"), (5, "p"), (7, "min")],
            SkeletonId::Maj7Sus2 => &[(2, "maj"), (5, "p"), (7, "maj")],
            SkeletonId::Maj7Sus4 => &[(4, "p"), (5, "p"), (7, "maj")],
        }
    }

    /// 对应 97 内部词典中的纯骨架元数据行。
    pub fn formula_meta(self) -> Option<&'static ChordFormulaData> {
        let id = self.as_str();
        CHORD_FORMULAS.iter().find(|f| f.id == id)
    }
}

impl fmt::Display for SkeletonId {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.as_str())
    }
}

impl FromStr for SkeletonId {
    type Err = Music12Error;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        Self::parse(s).ok_or_else(|| {
            Music12Error::Chord(crate::chord::ChordError(format!(
                "Invalid skeletonId {:?}: must be one of the 18 atomic chord skeletons.",
                s
            )))
        })
    }
}

/// 判断字符串是否为 18 个原子骨架 ID 之一。
pub fn is_skeleton_id(id: &str) -> bool {
    SkeletonId::parse(id).is_some()
}

/// 判断字符串是否为 6 个三音/挂留根基骨架 ID 之一。
pub fn is_triad_skeleton_id(id: &str) -> bool {
    TriadSkeletonId::parse(id).is_some()
}

/// 规范态骨架分解结果（spec/04 §1.2）。
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct SkeletonDecomposition {
    pub skeleton_id: SkeletonId,
    pub triad_skeleton_id: TriadSkeletonId,
    pub is_skeleton: bool,
    pub decorations: BTreeMap<u8, String>,
}

/// 将任意有效音程面板（度数 2..=13 → 音程类型）唯一分解为规范 `(skeleton_id, decorations)`。
pub fn decompose_interval_panel(
    panel: &BTreeMap<u8, String>,
    fallback_skeleton: SkeletonId,
) -> SkeletonDecomposition {
    let d2 = panel.get(&2).map(String::as_str);
    let d3 = panel.get(&3).map(String::as_str);
    let d4 = panel.get(&4).map(String::as_str);
    let d5 = panel.get(&5).map(String::as_str);
    let d6 = panel.get(&6).map(String::as_str);
    let d7 = panel.get(&7).map(String::as_str);

    let fallback_triad = fallback_skeleton.triad_skeleton_id();
    let core = if d3 == Some("maj") {
        Some("maj")
    } else if d3 == Some("min") {
        Some("min")
    } else if d3.is_none() && d2 == Some("maj") && d4 == Some("p") {
        if fallback_triad == TriadSkeletonId::Sus4 {
            Some("sus4")
        } else {
            Some("sus2")
        }
    } else if d3.is_none() && d2 == Some("maj") {
        Some("sus2")
    } else if d3.is_none() && d4 == Some("p") {
        Some("sus4")
    } else {
        None
    };

    let skeleton_id = match core {
        Some("maj") => {
            if d7 == Some("maj") {
                SkeletonId::Maj7
            } else if d7 == Some("min") {
                SkeletonId::Dom7
            } else if d7.is_none()
                && d6 == Some("maj")
                && (d5 == Some("p") || (d5.is_none() && fallback_skeleton == SkeletonId::Maj6))
            {
                SkeletonId::Maj6
            } else if d7.is_none() && d5 == Some("aug") {
                SkeletonId::Aug3
            } else {
                SkeletonId::Maj3
            }
        }
        Some("min") => {
            if d7 == Some("maj") {
                SkeletonId::MinMaj7
            } else if d7 == Some("min") {
                if d5 == Some("dim") {
                    SkeletonId::HalfDim7
                } else {
                    SkeletonId::Min7
                }
            } else if d7 == Some("dim") {
                if d5 == Some("dim") {
                    SkeletonId::Dim7
                } else {
                    SkeletonId::Min3
                }
            } else if d7.is_none()
                && d6 == Some("maj")
                && (d5 == Some("p") || (d5.is_none() && fallback_skeleton == SkeletonId::Min6))
            {
                SkeletonId::Min6
            } else if d7.is_none() && d5 == Some("dim") {
                SkeletonId::Dim3
            } else {
                SkeletonId::Min3
            }
        }
        Some("sus2") => {
            if d7 == Some("maj") {
                SkeletonId::Maj7Sus2
            } else if d7 == Some("min") {
                SkeletonId::Dom7Sus2
            } else {
                SkeletonId::Sus2
            }
        }
        Some("sus4") => {
            if d7 == Some("maj") {
                SkeletonId::Maj7Sus4
            } else if d7 == Some("min") {
                SkeletonId::Dom7Sus4
            } else {
                SkeletonId::Sus4
            }
        }
        _ => fallback_skeleton,
    };

    let base_map = skeleton_id.degree_map();
    let mut decorations = BTreeMap::new();

    for &deg in &CHORD_DEGREES {
        let base_val = base_map
            .iter()
            .find(|(d, _)| *d == deg)
            .map(|(_, itv)| *itv);
        let cur_val = panel.get(&deg).map(String::as_str);

        if let Some(bv) = base_val {
            match cur_val {
                None => {
                    decorations.insert(deg, "omit".to_string());
                }
                Some(cv) if cv != bv => {
                    decorations.insert(deg, cv.to_string());
                }
                _ => {}
            }
        } else if let Some(cv) = cur_val {
            decorations.insert(deg, cv.to_string());
        }
    }

    SkeletonDecomposition {
        skeleton_id,
        triad_skeleton_id: skeleton_id.triad_skeleton_id(),
        is_skeleton: decorations.is_empty(),
        decorations,
    }
}

/// 从音程列表推导骨架与装饰分解。
pub fn derive_skeleton(interval_list: &[Option<IntervalRef>]) -> SkeletonDecomposition {
    let mut panel = BTreeMap::new();
    for slot in interval_list.iter().flatten() {
        panel.insert(slot.num, slot.itype.to_string());
    }
    decompose_interval_panel(&panel, SkeletonId::Maj3)
}

/// 生成 `(skeleton_id, decorations)` 的唯一确定性哈希键，用于 O(1) 逆查内部 97 词典。
pub fn serialize_skeleton_decoration_key(
    skeleton_id: SkeletonId,
    decorations: &BTreeMap<u8, String>,
) -> String {
    let mut parts = Vec::new();
    for &deg in &CHORD_DEGREES {
        if let Some(val) = decorations.get(&deg)
            && !val.is_empty()
        {
            parts.push(format!("{}:{}", deg, val));
        }
    }
    format!("{}|{}", skeleton_id.as_str(), parts.join(","))
}

fn skeleton_lookup_table() -> &'static HashMap<String, &'static ChordFormulaData> {
    static TABLE: OnceLock<HashMap<String, &'static ChordFormulaData>> = OnceLock::new();
    TABLE.get_or_init(|| {
        let mut map = HashMap::with_capacity(CHORD_FORMULAS.len());
        for formula in CHORD_FORMULAS {
            if let Some(skel) = SkeletonId::parse(formula.skeleton_id) {
                let mut dec = BTreeMap::new();
                for &(deg, val) in formula.decorations {
                    dec.insert(deg, val.to_string());
                }
                let key = serialize_skeleton_decoration_key(skel, &dec);
                map.insert(key, formula);
            }
        }
        map
    })
}

/// 用 `(skeleton_id, decorations)` O(1) 逆查内部 97 词典。
pub fn match_chord_formula_by_skeleton(
    skeleton_id: SkeletonId,
    decorations: &BTreeMap<u8, String>,
) -> Option<&'static ChordFormulaData> {
    let key = serialize_skeleton_decoration_key(skeleton_id, decorations);
    skeleton_lookup_table().get(&key).copied()
}

/// 标签交集查询（镜像 getChordFormulaByTags：必须同时含所有标签；空标签返回全部）。
pub fn by_tags(tags: &[&str]) -> Vec<&'static ChordFormulaData> {
    CHORD_FORMULAS
        .iter()
        .filter(|formula| tags.iter().all(|tag| formula.tags.contains(tag)))
        .collect()
}

/// 按公式 ID 取元数据；未知 ID 报错（错误串与 TS 逐字一致）。
pub fn meta_by_id(chord_formula_id: &str) -> Result<&'static ChordFormulaData, Music12Error> {
    CHORD_FORMULAS
        .iter()
        .find(|formula| formula.id == chord_formula_id)
        .ok_or_else(|| {
            Music12Error::NotFound(format!("Chord formula not found: {}", chord_formula_id))
        })
}

/// 全部公式元数据（定义序，97 条）。
pub fn all_meta_list() -> Vec<&'static ChordFormulaData> {
    CHORD_FORMULAS.iter().collect()
}
