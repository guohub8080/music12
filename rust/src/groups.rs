//! 调式族分组（镜像 SCALE_MODE_GROUPS）+ 定义序 ID 表 + 归属查询。

/// 组键 → 调式 ID 列表。镜像 TS SCALE_MODE_GROUPS（含 SYMMETRIC_HEXATONIC 漂移防线组）。
pub static GROUPS: &[(&str, &[&str])] = &[
    // 自然大调族（含 IONIAN/AEOLIAN 别名键）
    (
        "DIATONIC",
        &[
            "NATURAL_MAJOR",
            "IONIAN",
            "DORIAN",
            "PHRYGIAN",
            "LYDIAN",
            "MIXOLYDIAN",
            "NATURAL_MINOR",
            "AEOLIAN",
            "LOCRIAN",
        ],
    ),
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
    ("MELODIC_MAJOR", &["MELODIC_MAJOR_DESCENDING"]),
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
    (
        "MELODIC_MINOR",
        &[
            "MELODIC_MINOR_ASCENDING",
            "DORIAN_FLAT2",
            "LYDIAN_AUGMENTED",
            "LYDIAN_DOMINANT",
            "LOCRIAN_SHARP2",
            "MIXOLYDIAN_FLAT6",
            "ALTERED",
        ],
    ),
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
    ("CHINESE_PENTATONIC", &["GONG", "SHANG", "JUE", "ZHI", "YU"]),
    (
        "CHINESE_YAYUE",
        &[
            "YA_YUE_GONG",
            "YA_YUE_SHANG",
            "YA_YUE_JUE",
            "YA_YUE_ZHI",
            "YA_YUE_YU",
        ],
    ),
    (
        "CHINESE_QINGYUE",
        &[
            "QING_YUE_GONG",
            "QING_YUE_SHANG",
            "QING_YUE_JUE",
            "QING_YUE_ZHI",
            "QING_YUE_YU",
        ],
    ),
    (
        "CHINESE_YANYUE",
        &[
            "YAN_YUE_GONG",
            "YAN_YUE_SHANG",
            "YAN_YUE_JUE",
            "YAN_YUE_ZHI",
            "YAN_YUE_YU",
        ],
    ),
    ("NEAPOLITAN", &["NEAPOLITAN_MAJOR", "NEAPOLITAN_MINOR"]),
    ("HUNGARIAN", &["HUNGARIAN_MAJOR"]),
    (
        "SYMMETRIC_HEXATONIC",
        &["WHOLE_TONE", "PROMETHEUS", "AUGMENTED"],
    ),
];

/// 全部调式 ID（定义序，63 条）。
pub fn ids() -> Vec<&'static str> {
    crate::data::SCALE_MODES.iter().map(|m| m.id).collect()
}

/// 调式 ID 所属的全部组键（按键名字典序返回；无组返回空）。
pub fn group_of(scale_mode_id: &str) -> Vec<&'static str> {
    let mut out: Vec<&'static str> = Vec::new();
    for (group_key, members) in GROUPS {
        if members.contains(&scale_mode_id) {
            out.push(*group_key);
        }
    }
    out
}
