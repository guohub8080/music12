//! 第一层调式半音模板（45 唯一 `ScaleMode`）与文化角色档案（63 `ScaleProfile`）查询，
//! 对齐 typescript/ScaleMode/ + spec/05 §8。

use std::fmt;

pub use crate::data::types::{
    ScaleDegreeProfileData, ScaleDegreeRole, ScaleModeData, ScaleProfileData,
};
use crate::data::{SCALE_MODES, SCALE_PROFILES};
use crate::error::Music12Error;

/// 63 张文化与音级角色档案卡类型别名。
pub type ScaleProfile = ScaleProfileData;

/// 单音级文化与半音倾向档案类型别名。
pub type ScaleDegreeProfile = ScaleDegreeProfileData;

/// 八类调式文化/理论体系枚举（spec/05 §8.2）。
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]
pub enum ScaleSystem {
    WesternTonal,
    WesternModal,
    WesternSymmetric,
    ChinesePentatonic,
    ChineseYayue,
    ChineseQingyue,
    ChineseYanyue,
    WorldOther,
}

impl ScaleSystem {
    pub fn as_str(self) -> &'static str {
        match self {
            ScaleSystem::WesternTonal => "western_tonal",
            ScaleSystem::WesternModal => "western_modal",
            ScaleSystem::WesternSymmetric => "western_symmetric",
            ScaleSystem::ChinesePentatonic => "chinese_pentatonic",
            ScaleSystem::ChineseYayue => "chinese_yayue",
            ScaleSystem::ChineseQingyue => "chinese_qingyue",
            ScaleSystem::ChineseYanyue => "chinese_yanyue",
            ScaleSystem::WorldOther => "world_other",
        }
    }

    pub fn parse(s: &str) -> Option<ScaleSystem> {
        match s {
            "western_tonal" => Some(ScaleSystem::WesternTonal),
            "western_modal" => Some(ScaleSystem::WesternModal),
            "western_symmetric" => Some(ScaleSystem::WesternSymmetric),
            "chinese_pentatonic" => Some(ScaleSystem::ChinesePentatonic),
            "chinese_yayue" => Some(ScaleSystem::ChineseYayue),
            "chinese_qingyue" => Some(ScaleSystem::ChineseQingyue),
            "chinese_yanyue" => Some(ScaleSystem::ChineseYanyue),
            "world_other" => Some(ScaleSystem::WorldOther),
            _ => None,
        }
    }
}

impl fmt::Display for ScaleSystem {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.as_str())
    }
}

impl ScaleProfileData {
    /// 获取解析后的体系枚举。
    pub fn scale_system(&self) -> Option<ScaleSystem> {
        ScaleSystem::parse(self.system)
    }

    /// 获取指定度数 (`1..=7`) 的角色与倾向描述。
    pub fn degree_profile(&self, degree: u8) -> Option<&'static ScaleDegreeProfileData> {
        self.degrees.iter().find(|d| d.degree == degree)
    }
}

/// 古典上下行便利别名 → 唯一结构 ID。
fn resolve_melodic_alias(input: &str) -> Option<&'static str> {
    match input {
        "MELODIC_MINOR" => Some("MELODIC_MINOR_ASCENDING"),
        "MELODIC_MINOR_DESCENDING" => Some("NATURAL_MINOR"),
        "MELODIC_MAJOR_ASCENDING" => Some("NATURAL_MAJOR"),
        _ => None,
    }
}

/// 将 45 唯一结构 ID、63 档案 ID 或古典上下行便利别名归一到唯一 `scale_mode_id`。
pub fn resolve_scale_mode_id(input: &str) -> Result<&'static str, Music12Error> {
    if let Some(mode) = SCALE_MODES.iter().find(|m| m.id == input) {
        return Ok(mode.id);
    }
    if let Some(profile) = SCALE_PROFILES.iter().find(|p| p.profile_id == input) {
        return Ok(profile.canonical_mode_id);
    }
    if let Some(alias_target) = resolve_melodic_alias(input) {
        return Ok(alias_target);
    }
    Err(Music12Error::NotFound(format!(
        "ScaleMode not found: {}",
        input
    )))
}

/// 将 45 唯一结构 ID、63 档案 ID 或古典上下行便利别名解析为激活的 `profile_id`。
pub fn resolve_scale_profile_id(input: &str) -> Result<&'static str, Music12Error> {
    if let Some(profile) = SCALE_PROFILES.iter().find(|p| p.profile_id == input) {
        return Ok(profile.profile_id);
    }
    if let Some(alias_target) = resolve_melodic_alias(input) {
        return Ok(alias_target);
    }
    Err(Music12Error::NotFound(format!(
        "ScaleMode not found: {}",
        input
    )))
}

/// 获取某调式结构名下的全部 1:N 文化与音级角色档案卡（主档案排首；兼容 45 结构 ID / 63 档案 ID / 别名）。
pub fn get_scale_profiles(
    mode_or_profile_id: &str,
) -> Result<Vec<&'static ScaleProfile>, Music12Error> {
    let canonical = resolve_scale_mode_id(mode_or_profile_id)?;
    let mode = SCALE_MODES
        .iter()
        .find(|m| m.id == canonical)
        .ok_or_else(|| {
            Music12Error::NotFound(format!("ScaleMode not found: {}", mode_or_profile_id))
        })?;
    let mut out = Vec::with_capacity(mode.profile_ids.len());
    for &pid in mode.profile_ids {
        if let Some(profile) = SCALE_PROFILES.iter().find(|p| p.profile_id == pid) {
            out.push(profile);
        }
    }
    Ok(out)
}

/// 按 63 档案 ID 精确读取单张 `ScaleProfile` 档案卡。
pub fn get_scale_profile_by_id(profile_id: &str) -> Result<&'static ScaleProfile, Music12Error> {
    SCALE_PROFILES
        .iter()
        .find(|p| p.profile_id == profile_id)
        .ok_or_else(|| Music12Error::NotFound(format!("ScaleProfile not found: {}", profile_id)))
}

/// 全部 63 张文化与音级角色档案卡（定义序）。
pub fn get_all_scale_profile_list() -> Vec<&'static ScaleProfile> {
    SCALE_PROFILES.iter().collect()
}

/// 标签交集查询（镜像 `getScaleModeByTags`；空标签返回全部 45 条唯一结构）。
pub fn get_scale_mode_by_tags(tags: &[&str]) -> Vec<&'static ScaleModeData> {
    SCALE_MODES
        .iter()
        .filter(|mode| tags.iter().all(|tag| mode.tags.contains(tag)))
        .collect()
}

/// 兼容简名别名：等价于 `get_scale_mode_by_tags`。
pub fn by_tags(tags: &[&str]) -> Vec<&'static ScaleModeData> {
    get_scale_mode_by_tags(tags)
}

/// 按 45 结构 ID / 63 档案 ID / 别名读取第一层 `ScaleModeData`。
pub fn get_scale_mode_meta_by_id(
    mode_or_profile_id: &str,
) -> Result<&'static ScaleModeData, Music12Error> {
    let canonical = resolve_scale_mode_id(mode_or_profile_id)?;
    SCALE_MODES
        .iter()
        .find(|mode| mode.id == canonical)
        .ok_or_else(|| {
            Music12Error::NotFound(format!("Scale mode not found: {}", mode_or_profile_id))
        })
}

/// 兼容简名别名：等价于 `get_scale_mode_meta_by_id`。
pub fn meta_by_id(mode_or_profile_id: &str) -> Result<&'static ScaleModeData, Music12Error> {
    get_scale_mode_meta_by_id(mode_or_profile_id)
}

/// 全部 45 个唯一调式元数据（定义序）。
pub fn all_meta_list() -> Vec<&'static ScaleModeData> {
    SCALE_MODES.iter().collect()
}
