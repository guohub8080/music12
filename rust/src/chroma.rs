//! 栈上热路径 Chroma 模板打分与带权 MIDI 识别引擎（spec/06 §10 + spec/09 §6.2.6）。
//!
//! - 单帧热路径 `score_chroma(&[f32; 12], &ChromaScoreConfig)` 在栈上完成归一化与静态模板遍历，
//!   零 `Chord` 构造、零临时 `HashMap` 分配。
//! - 5 档词表预设（默认 `Standard51`）与 5 级确定性并列决胜序与 TS 100% 精确一致。

use std::sync::OnceLock;

use crate::chord::ChordError;
use crate::chordformula::SkeletonId;
use crate::data::CHORD_FORMULAS;
use crate::error::Music12Error;

/// Chroma 打分候选词表预设（spec/06 §10.3）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Default)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ChromaPreset {
    Triad,
    Pop14,
    Skeleton18,
    #[default]
    Standard51,
    All97,
}

impl ChromaPreset {
    pub fn as_str(self) -> &'static str {
        match self {
            ChromaPreset::Triad => "triad",
            ChromaPreset::Pop14 => "pop14",
            ChromaPreset::Skeleton18 => "skeleton18",
            ChromaPreset::Standard51 => "standard51",
            ChromaPreset::All97 => "all97",
        }
    }

    pub fn parse(s: &str) -> Option<ChromaPreset> {
        match s {
            "triad" => Some(ChromaPreset::Triad),
            "pop14" => Some(ChromaPreset::Pop14),
            "skeleton18" => Some(ChromaPreset::Skeleton18),
            "standard51" => Some(ChromaPreset::Standard51),
            "all97" => Some(ChromaPreset::All97),
            _ => None,
        }
    }
}

/// `score_chroma` / `find_chord_weighted` 配置（spec/06 §10.1）。
#[derive(Debug, Clone, PartialEq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ChromaScoreConfig {
    /// 可选低音通道 12 维非负权重
    pub bass_chroma: Option<[f32; 12]>,
    /// 返回前 K 条候选（正整数，默认 5）
    pub top_k: usize,
    /// 词表预设（与 `formula_ids` 互斥，`formula_ids` 优先；默认 `Standard51`）
    pub preset: ChromaPreset,
    /// 显式指定候选公式 ID 列表（覆盖 `preset`）
    pub formula_ids: Option<Vec<String>>,
    /// 按 `derive_tags` 过滤候选公式（AND 语义）
    pub tags: Vec<String>,
    /// 是否纳入 2 音强力和弦 `power5` 模板（默认 `true`）
    pub include_power_chord: bool,
    /// 多余音惩罚系数 α（默认 0.50）
    pub extra_tone_penalty: f64,
    /// 缺音惩罚系数 β（默认 0.35）
    pub missing_tone_penalty: f64,
    /// 根音偏置 γ_root（默认 0.15）
    pub root_bias: f64,
    /// 低音偏置 γ_bass（默认 0.25）
    pub bass_weight: f64,
    /// 超过 3 音后的复杂度先验惩罚 λ_comp（默认 0.04）
    pub complexity_penalty: f64,
}

impl Default for ChromaScoreConfig {
    fn default() -> Self {
        ChromaScoreConfig {
            bass_chroma: None,
            top_k: 5,
            preset: ChromaPreset::Standard51,
            formula_ids: None,
            tags: Vec::new(),
            include_power_chord: true,
            extra_tone_penalty: 0.50,
            missing_tone_penalty: 0.35,
            root_bias: 0.15,
            bass_weight: 0.25,
            complexity_penalty: 0.04,
        }
    }
}

/// Chroma 打分候选结果（spec/06 §10.1；天然零胶水直通 `format_chord_symbol` / `simplify_chord` / `format_chord_degree`）。
#[derive(Debug, Clone, PartialEq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct ChromaChordCandidate {
    pub root_piano_key_id: u8,
    pub skeleton_id: Option<SkeletonId>,
    pub formula_id: String,
    pub score: f64,
    pub matched_energy: f64,
    pub extra_energy: f64,
    pub coverage: f64,
    pub notes_num: u8,
    pub bass_piano_key_id: Option<u8>,
}

/// 带权 MIDI 音符输入（spec/06 §10.1）。
#[derive(Debug, Clone, Copy, PartialEq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub struct WeightedMidiNote {
    pub midi: i32,
    /// 权重（缺省 1.0，必须有限且 > 0）
    pub weight: Option<f64>,
}

#[derive(Clone, Copy)]
struct ChromaTemplate {
    formula_id: &'static str,
    skeleton_id: Option<SkeletonId>,
    offsets: [u8; 7],
    notes_num: u8,
    tags: &'static [&'static str],
}

const TRIAD_IDS: &[&str] = &["maj3", "min3", "dim3", "aug3", "sus2", "sus4"];

const POP14_IDS: &[&str] = &[
    "maj3", "min3", "dim3", "aug3", "sus2", "sus4", "maj7", "dom7", "min7", "dim7", "halfdim7",
    "maj6", "min6", "maj3add9",
];

const SKELETON18_IDS: &[&str] = &[
    "maj3", "min3", "dim3", "aug3", "sus2", "sus4", "maj6", "min6", "maj7", "dom7", "min7",
    "halfdim7", "dim7", "minmaj7", "dom7sus2", "dom7sus4", "maj7sus2", "maj7sus4",
];

const STANDARD51_IDS: &[&str] = &[
    "maj3",
    "min3",
    "dim3",
    "aug3",
    "sus2",
    "sus4",
    "maj7",
    "dom7",
    "min7",
    "dim7",
    "halfdim7",
    "maj6",
    "min6",
    "maj3add9",
    "minmaj7",
    "maj7#5",
    "maj3b5",
    "maj3add11",
    "min3add9",
    "min3add11",
    "maj6add9",
    "min6add9",
    "maj3add2",
    "min3add2",
    "maj3add#11",
    "min3add#11",
    "sus2add6",
    "sus4add6",
    "dom7sus2",
    "dom7sus4",
    "maj7sus2",
    "maj7sus4",
    "dom9sus4",
    "dom13sus4",
    "maj9",
    "dom9",
    "min9",
    "maj11",
    "dom11",
    "min11",
    "maj13",
    "dom13",
    "min13",
    "dom7#5",
    "dom7b5",
    "dom7b9",
    "dom7#9",
    "dom7#11",
    "dom7b13",
    "maj7#11",
    "min7b9",
];

const TIE_EPSILON: f64 = 1e-9;

/// 模块一次性预构建 98 条静态紧凑模板（97 公式 + `power5`），运行时零 `HashMap` / 零 `Chord` 分配。
fn all_templates() -> &'static [ChromaTemplate] {
    static TEMPLATES: OnceLock<Vec<ChromaTemplate>> = OnceLock::new();
    TEMPLATES.get_or_init(|| {
        let mut out = Vec::with_capacity(CHORD_FORMULAS.len() + 1);
        for meta in CHORD_FORMULAS {
            let mut offsets = [0u8; 7];
            let mut len = 1usize;
            offsets[0] = 0;
            for &semi in meta.semitones_list {
                let pc = (((semi as i32 % 12) + 12) % 12) as u8;
                if !offsets[..len].contains(&pc) && len < 7 {
                    offsets[len] = pc;
                    len += 1;
                }
            }
            out.push(ChromaTemplate {
                formula_id: meta.id,
                skeleton_id: SkeletonId::parse(meta.skeleton_id),
                offsets,
                notes_num: len as u8,
                tags: meta.tags,
            });
        }
        out.push(ChromaTemplate {
            formula_id: "power5",
            skeleton_id: None,
            offsets: [0, 7, 0, 0, 0, 0, 0],
            notes_num: 2,
            tags: &[],
        });
        out
    })
}

fn find_template_by_id(id: &str) -> Option<ChromaTemplate> {
    all_templates()
        .iter()
        .find(|tpl| tpl.formula_id == id)
        .copied()
}

fn validate_non_negative_finite(val: f64, name: &str) -> Result<(), Music12Error> {
    if !val.is_finite() || val < 0.0 {
        return Err(Music12Error::InvalidInput(format!(
            "{} must be finite and non-negative.",
            name
        )));
    }
    Ok(())
}

fn validate_chroma_f64(vec: &[f64; 12], name: &str) -> Result<f64, Music12Error> {
    let mut sum = 0.0f64;
    for &v in vec {
        if !v.is_finite() || v < 0.0 {
            return Err(Music12Error::Chord(ChordError(format!(
                "{} values must be finite and non-negative.",
                name
            ))));
        }
        sum += v;
    }
    Ok(sum)
}

fn resolve_candidate_templates(
    cfg: &ChromaScoreConfig,
) -> Result<Vec<ChromaTemplate>, Music12Error> {
    let mut templates: Vec<ChromaTemplate> = Vec::with_capacity(98);

    if let Some(ref fids) = cfg.formula_ids {
        for fid in fids {
            let tpl = find_template_by_id(fid).ok_or_else(|| {
                Music12Error::Chord(ChordError(format!(
                    "Unknown chord formulaId in scoreChroma: {:?}.",
                    fid
                )))
            })?;
            if !cfg.include_power_chord && tpl.formula_id == "power5" {
                continue;
            }
            if !templates
                .iter()
                .any(|existing| existing.formula_id == tpl.formula_id)
            {
                templates.push(tpl);
            }
        }
    } else {
        match cfg.preset {
            ChromaPreset::All97 => {
                for &tpl in all_templates() {
                    if tpl.formula_id == "power5" {
                        continue;
                    }
                    templates.push(tpl);
                }
            }
            preset => {
                let ids: &[&str] = match preset {
                    ChromaPreset::Triad => TRIAD_IDS,
                    ChromaPreset::Pop14 => POP14_IDS,
                    ChromaPreset::Skeleton18 => SKELETON18_IDS,
                    ChromaPreset::Standard51 => STANDARD51_IDS,
                    ChromaPreset::All97 => &[],
                };
                for &id in ids {
                    if let Some(tpl) = find_template_by_id(id) {
                        templates.push(tpl);
                    }
                }
            }
        }
        if cfg.include_power_chord
            && let Some(power5) = find_template_by_id("power5")
        {
            templates.push(power5);
        }
    }

    if !cfg.tags.is_empty() {
        templates.retain(|tpl| cfg.tags.iter().all(|req| tpl.tags.contains(&req.as_str())));
    }

    Ok(templates)
}

fn score_chroma_f64(
    chroma: &[f64; 12],
    bass_chroma: Option<&[f64; 12]>,
    cfg: &ChromaScoreConfig,
) -> Result<Vec<ChromaChordCandidate>, Music12Error> {
    let chroma_sum = validate_chroma_f64(chroma, "chroma")?;

    let bass_sum = match bass_chroma {
        Some(bc) => validate_chroma_f64(bc, "bassChroma")?,
        None => 0.0,
    };

    if cfg.top_k < 1 {
        return Err(Music12Error::InvalidInput(
            "topK must be a positive integer.".to_string(),
        ));
    }

    validate_non_negative_finite(cfg.extra_tone_penalty, "extraTonePenalty")?;
    validate_non_negative_finite(cfg.missing_tone_penalty, "missingTonePenalty")?;
    validate_non_negative_finite(cfg.root_bias, "rootBias")?;
    validate_non_negative_finite(cfg.bass_weight, "bassWeight")?;
    validate_non_negative_finite(cfg.complexity_penalty, "complexityPenalty")?;

    let templates = resolve_candidate_templates(cfg)?;

    if chroma_sum == 0.0 || templates.is_empty() {
        return Ok(Vec::new());
    }

    // 栈上归一化 12 维主/低音向量
    let mut c_norm = [0.0f64; 12];
    for i in 0..12 {
        c_norm[i] = chroma[i] / chroma_sum;
    }

    let mut b_norm = [0.0f64; 12];
    let mut bass_piano_key_id: Option<u8> = None;
    if let Some(bc) = bass_chroma
        && bass_sum > 0.0
    {
        let mut best_idx = 0u8;
        let mut best_val = -1.0f64;
        for i in 0..12 {
            let val = bc[i] / bass_sum;
            b_norm[i] = val;
            if val > best_val {
                best_val = val;
                best_idx = i as u8;
            }
        }
        bass_piano_key_id = Some(best_idx);
    }

    let alpha = cfg.extra_tone_penalty;
    let beta = cfg.missing_tone_penalty;
    let gamma_root = cfg.root_bias;
    let gamma_bass = cfg.bass_weight;
    let lambda_comp = cfg.complexity_penalty;

    let mut candidates = Vec::with_capacity(templates.len() * 12);

    for tpl in &templates {
        let n = tpl.notes_num as usize;
        let n_f64 = n as f64;
        let tau = 1.0 / (4.0 * n_f64);
        let extra_tones = if n > 3 { (n - 3) as f64 } else { 0.0 };

        for r in 0u8..12 {
            let mut matched_energy = 0.0f64;
            let mut cov_acc = 0.0f64;

            for &off in &tpl.offsets[..n] {
                let pk = ((r + off) % 12) as usize;
                let ck = c_norm[pk];
                matched_energy += ck;
                let ratio = ck / tau;
                cov_acc += if ratio >= 1.0 { 1.0 } else { ratio };
            }

            let extra_energy = (1.0 - matched_energy).max(0.0);
            let coverage = cov_acc / n_f64;
            let miss_ratio = 1.0 - coverage;

            let score = matched_energy - alpha * extra_energy - beta * miss_ratio
                + gamma_root * c_norm[r as usize]
                + gamma_bass * b_norm[r as usize]
                - lambda_comp * extra_tones;

            candidates.push(ChromaChordCandidate {
                root_piano_key_id: r,
                skeleton_id: tpl.skeleton_id,
                formula_id: tpl.formula_id.to_string(),
                score,
                matched_energy,
                extra_energy,
                coverage,
                notes_num: tpl.notes_num,
                bass_piano_key_id,
            });
        }
    }

    // 5 级确定性并列决胜序（spec/06 §10.3）
    candidates.sort_by(|a, b| {
        if (a.score - b.score).abs() > TIE_EPSILON {
            return b.score.total_cmp(&a.score);
        }
        if (a.matched_energy - b.matched_energy).abs() > TIE_EPSILON {
            return b.matched_energy.total_cmp(&a.matched_energy);
        }
        a.notes_num
            .cmp(&b.notes_num)
            .then_with(|| a.root_piano_key_id.cmp(&b.root_piano_key_id))
            .then_with(|| a.formula_id.cmp(&b.formula_id))
    });

    candidates.truncate(cfg.top_k);
    Ok(candidates)
}

/// 12 维定长栈上 Chroma 向量模板打分引擎（spec/06 §10.1–§10.3 + spec/09 §6.2.6）。
pub fn score_chroma(
    chroma: &[f32; 12],
    cfg: &ChromaScoreConfig,
) -> Result<Vec<ChromaChordCandidate>, Music12Error> {
    let mut chroma_f64 = [0.0f64; 12];
    for i in 0..12 {
        chroma_f64[i] = chroma[i] as f64;
    }
    let bass_f64 = cfg.bass_chroma.map(|bc| {
        let mut out = [0.0f64; 12];
        for i in 0..12 {
            out[i] = bc[i] as f64;
        }
        out
    });
    score_chroma_f64(&chroma_f64, bass_f64.as_ref(), cfg)
}

/// 切片入口：自动校验长度必须为 12 后委托 `score_chroma`。
pub fn score_chroma_slice(
    chroma: &[f32],
    cfg: &ChromaScoreConfig,
) -> Result<Vec<ChromaChordCandidate>, Music12Error> {
    if chroma.len() != 12 {
        return Err(Music12Error::Chord(ChordError(
            "chroma must have length 12.".to_string(),
        )));
    }
    let mut arr = [0.0f32; 12];
    arr.copy_from_slice(chroma);
    score_chroma(&arr, cfg)
}

/// 带权 MIDI 纵切窗口和弦识别（支持 2 音强力和弦与 8+ 音带经过音/噪声窗口，spec/06 §10.4）。
pub fn find_chord_weighted(
    notes: &[WeightedMidiNote],
    cfg: &ChromaScoreConfig,
) -> Result<Vec<ChromaChordCandidate>, Music12Error> {
    for item in notes {
        let w = item.weight.unwrap_or(1.0);
        if !w.is_finite() || w <= 0.0 {
            return Err(Music12Error::InvalidInput(
                "Each weighted note weight must be a finite positive number.".to_string(),
            ));
        }
    }

    if notes.is_empty() {
        return Ok(Vec::new());
    }

    let mut chroma = [0.0f64; 12];
    let mut min_midi = i32::MAX;
    for item in notes {
        let w = item.weight.unwrap_or(1.0);
        let pk = (((item.midi % 12) + 12) % 12) as usize;
        chroma[pk] += w;
        if item.midi < min_midi {
            min_midi = item.midi;
        }
    }

    let bass_f64 = match cfg.bass_chroma {
        Some(bc) => {
            let mut out = [0.0f64; 12];
            for i in 0..12 {
                out[i] = bc[i] as f64;
            }
            out
        }
        None => {
            let mut auto_bass = [0.0f64; 12];
            for item in notes {
                if item.midi <= min_midi + 2 {
                    let w = item.weight.unwrap_or(1.0);
                    let pk = (((item.midi % 12) + 12) % 12) as usize;
                    auto_bass[pk] += w;
                }
            }
            auto_bass
        }
    };

    score_chroma_f64(&chroma, Some(&bass_f64), cfg)
}
