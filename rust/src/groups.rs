//! 调式族分组（镜像 v6.0 SCALE_MODE_GROUPS：45 个唯一客观结构，零重复）+ 63 档案 ID 表 + 归属查询。

/// 组键 → 45 个唯一客观调式结构 ID 列表（并集恰为全部 45 个唯一结构）。
pub static GROUPS: &[(&str, &[&str])] = &[
    // 自然七调式 (7)
    (
        "DIATONIC",
        &[
            "NATURAL_MAJOR",
            "DORIAN",
            "PHRYGIAN",
            "LYDIAN",
            "MIXOLYDIAN",
            "NATURAL_MINOR",
            "LOCRIAN",
        ],
    ),
    // 和声大调族 (7)
    (
        "HARMONIC_MAJOR",
        &[
            "HARMONIC_MAJOR",
            "DORIAN_FLAT5",
            "PHRYGIAN_FLAT4",
            "LYDIAN_FLAT3",
            "MIXOLYDIAN_FLAT2",
            "LYDIAN_AUGMENTED_SHARP2",
            "LOCRIAN_DOUBLE_FLAT7",
        ],
    ),
    // 旋律大调 (1)
    ("MELODIC_MAJOR", &["MELODIC_MAJOR_DESCENDING"]),
    // 和声小调族 (7)
    (
        "HARMONIC_MINOR",
        &[
            "HARMONIC_MINOR",
            "LOCRIAN_SHARP6",
            "IONIAN_SHARP5",
            "DORIAN_SHARP4",
            "PHRYGIAN_DOMINANT",
            "LYDIAN_SHARP2",
            "ULTRA_LOCRIAN",
        ],
    ),
    // 旋律小调族其余 6 个独有结构 (6)
    (
        "MELODIC_MINOR",
        &[
            "MELODIC_MINOR_ASCENDING",
            "DORIAN_FLAT2",
            "LYDIAN_AUGMENTED",
            "LYDIAN_DOMINANT",
            "LOCRIAN_SHARP2",
            "ALTERED",
        ],
    ),
    // 双重和声调式族 (6)
    (
        "DOUBLE_HARMONIC",
        &[
            "DOUBLE_HARMONIC_MAJOR",
            "HUNGARIAN_MINOR",
            "ORIENTAL",
            "IONIAN_SHARP2_SHARP5",
            "LYDIAN_SHARP2_SHARP6",
            "ULTRAPHRYGIAN",
        ],
    ),
    // 中国传统五声调式 (5)
    ("CHINESE_PENTATONIC", &["GONG", "SHANG", "JUE", "ZHI", "YU"]),
    // 其他常用系 (3)
    ("NEAPOLITAN", &["NEAPOLITAN_MAJOR", "NEAPOLITAN_MINOR"]),
    ("HUNGARIAN", &["HUNGARIAN_MAJOR"]),
    // 对称/特构六声 (3)
    (
        "SYMMETRIC_HEXATONIC",
        &["WHOLE_TONE", "PROMETHEUS", "AUGMENTED"],
    ),
];

/// 全部 45 个唯一调式结构 ID（定义序）。
pub fn ids() -> Vec<&'static str> {
    crate::data::SCALE_MODES.iter().map(|m| m.id).collect()
}

/// 全部 63 张文化与音级角色档案 ID（定义序）。
pub fn profile_ids() -> Vec<&'static str> {
    crate::data::SCALE_PROFILES
        .iter()
        .map(|p| p.profile_id)
        .collect()
}

/// 调式 ID（兼容 45 结构 ID、63 档案 ID 与便利别名）所属的全部组键；无组返回空。
pub fn group_of(mode_or_profile_id: &str) -> Vec<&'static str> {
    let canonical =
        crate::scalemode::resolve_scale_mode_id(mode_or_profile_id).unwrap_or(mode_or_profile_id);
    let mut out: Vec<&'static str> = Vec::new();
    for (group_key, members) in GROUPS {
        if members.contains(&canonical) {
            out.push(*group_key);
        }
    }
    out
}
