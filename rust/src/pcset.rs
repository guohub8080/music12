//! findPcset — 集合论降级读法（fallback: FallbackMode::Pcset 时触发），与 typescript findPcset 对齐。
//!
//! 零 `gen_nearest_chords` 依赖：模块初始化期直接从第一层 `data::CHORD_FORMULAS`（97 条）的
//! `base_key_mask` 位旋转 12 根音构建轻量内存池。

use std::sync::OnceLock;

use crate::data;
use crate::keymask;
use crate::pianokey::SYMBOLS;

/// 最近邻实例（97 公式 × 12 根音中的等距并列者）
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct NearestInfo {
    pub formula_id: &'static str,
    pub root: u8,
    pub transform_string: String,
    pub mask_distance: u32,
}

/// 集合论身份
#[derive(Debug, Clone, PartialEq, Eq)]
#[cfg_attr(feature = "serde", derive(serde::Serialize))]
pub struct PcsetResult {
    pub level: u8,
    pub prime_form_ids: Vec<i32>,
    pub forte: &'static str,
    pub cn_name: &'static str,
    pub name: &'static str,
    pub description: &'static str,
    pub piano_key_ids_sorted: Vec<i32>,
    pub nearest_distance: u32,
    pub nearests: Vec<NearestInfo>,
}

struct ChordMaskEntry {
    formula_id: &'static str,
    root_piano_key_id: u8,
    key_mask: u16,
    piano_key_ids_sorted: Vec<i32>,
    /// 索引 pk (0..11) → 度数（0 表示不在该和弦内）
    pk_to_degree: [u8; 12],
}

fn chord_mask_pool() -> &'static [ChordMaskEntry] {
    static POOL: OnceLock<Vec<ChordMaskEntry>> = OnceLock::new();
    POOL.get_or_init(|| {
        let mut pool = Vec::with_capacity(data::CHORD_FORMULAS.len() * 12);
        for meta in data::CHORD_FORMULAS {
            for root in 0u8..12 {
                let mask = keymask::rotate(meta.base_key_mask, root as i32);
                let sorted = keymask::ids_from_key_mask(mask);
                let mut pk_to_degree = [0u8; 12];
                pk_to_degree[root as usize] = 1;
                for (slot, &semi) in meta.interval_list.iter().zip(meta.semitones_list.iter()) {
                    if let Some(iv) = slot {
                        let pk = (((root as i32 + semi as i32) % 12) + 12) % 12;
                        pk_to_degree[pk as usize] = iv.num;
                    }
                }
                pool.push(ChordMaskEntry {
                    formula_id: meta.id,
                    root_piano_key_id: root,
                    key_mask: mask,
                    piano_key_ids_sorted: sorted,
                    pk_to_degree,
                });
            }
        }
        pool
    })
}

fn key_of(ids: &[i32]) -> String {
    ids.iter()
        .map(|id| id.to_string())
        .collect::<Vec<_>>()
        .join(",")
}

/// 实例相对输入的差量描述：needRoot / omitN / extraS（空 = 完全一致）
fn describe_nearest(inst: &ChordMaskEntry, input_ids: &[i32]) -> String {
    let mut need_root = false;
    let mut omitted: Vec<String> = Vec::new();
    for &pk in &inst.piano_key_ids_sorted {
        if input_ids.contains(&pk) {
            continue;
        }
        let deg = inst.pk_to_degree[pk as usize];
        if deg == 1 {
            need_root = true;
        } else if deg > 0 {
            omitted.push(deg.to_string());
        }
    }
    let extras: Vec<&str> = input_ids
        .iter()
        .filter(|pk| !inst.piano_key_ids_sorted.contains(pk))
        .map(|&pk| SYMBOLS[pk as usize])
        .collect();
    let mut parts: Vec<String> = Vec::new();
    if need_root {
        parts.push("needRoot".to_string());
    }
    if !omitted.is_empty() {
        parts.push(format!("omit{}", omitted.join(",")));
    }
    if !extras.is_empty() {
        parts.push(format!("extra{}", extras.join(",")));
    }
    if parts.is_empty() {
        "(完全一致)".to_string()
    } else {
        parts.join(" ")
    }
}

/// prime form 命名 + 最近邻和弦实例（基于 `data::CHORD_FORMULAS` 位旋转实时计算）
pub fn find_pcset(ids: &[i32]) -> PcsetResult {
    let sorted = keymask::sorted_unique_ids(ids);
    let input_mask = keymask::key_mask_from_ids(&sorted);
    let pf_ids = keymask::ids_from_key_mask(keymask::prime_form_mask(input_mask));
    let mut result = PcsetResult {
        level: 3,
        prime_form_ids: pf_ids.clone(),
        forte: "",
        cn_name: "",
        name: "",
        description: "",
        piano_key_ids_sorted: sorted.clone(),
        nearest_distance: u32::MAX,
        nearests: Vec::new(),
    };
    let pf_key = key_of(&pf_ids);
    if let Some((_, named)) = data::PCSET_NAMES
        .iter()
        .find(|(entry_key, _)| *entry_key == pf_key)
    {
        result.forte = named.forte;
        result.cn_name = named.cn_name;
        result.name = named.name;
        result.description = named.description;
    }
    for inst in chord_mask_pool() {
        let distance = keymask::mask_distance(input_mask, inst.key_mask);
        if distance < result.nearest_distance {
            result.nearest_distance = distance;
            result.nearests.clear();
        }
        if distance == result.nearest_distance {
            result.nearests.push(NearestInfo {
                formula_id: inst.formula_id,
                root: inst.root_piano_key_id,
                transform_string: describe_nearest(inst, &sorted),
                mask_distance: distance,
            });
        }
    }
    if result.nearest_distance > 4 {
        result.nearests.clear();
    }
    result
}
