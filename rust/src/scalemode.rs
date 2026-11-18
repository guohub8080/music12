//! 调式查询三件——与 typescript/ScaleMode/methods/ 对齐。

use crate::data::SCALE_MODES;
use crate::data::types::ScaleModeData;

/// 标签交集查询（镜像 getScaleModeByTags）。
pub fn by_tags(tags: &[&str]) -> Vec<&'static ScaleModeData> {
    SCALE_MODES
        .iter()
        .filter(|mode| tags.iter().all(|tag| mode.tags.contains(tag)))
        .collect()
}

/// 按调式 ID 取元数据；未知 ID 报错（错误串与 TS 逐字一致）。
pub fn meta_by_id(scale_mode_id: &str) -> Result<&'static ScaleModeData, String> {
    SCALE_MODES
        .iter()
        .find(|mode| mode.id == scale_mode_id)
        .ok_or_else(|| format!("Scale mode not found: {}", scale_mode_id))
}

/// 全部调式元数据（定义序，63 条）。
pub fn all_meta_list() -> Vec<&'static ScaleModeData> {
    SCALE_MODES.iter().collect()
}
