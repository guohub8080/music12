//! 收尾批四件：deriveTags 全表对拍 / 调式族分组 / 变换推导 / 常用随机音符。

use music12::chord::{OriginChordInfo, get_chord_transform_by_piano_key_ids};
use music12::chordformula;
use music12::data::CHORD_FORMULAS;
use music12::derive_tags::derive_tags;
use music12::groups;
use music12::note_methods::{RandomNoteConfig, Xorshift64, get_normal_random_note};

/// 全 97 条公式：运行时推导必须与烘焙 tags 逐条一致（含 v6.0 maj3add2 / min3add2 的 "add" 标签）。
#[test]
fn derive_tags_full_table_vectors() {
    for formula in CHORD_FORMULAS.iter() {
        let got = derive_tags(formula.interval_list);
        let want: Vec<&str> = formula.tags.to_vec();
        assert_eq!(got, want, "formula {} derive mismatch", formula.id);
    }
    let maj3add2 = chordformula::meta_by_id("maj3add2").unwrap();
    assert!(maj3add2.tags.contains(&"add"));
    let min3add2 = chordformula::meta_by_id("min3add2").unwrap();
    assert!(min3add2.tags.contains(&"add"));
}

/// JSDoc 示例向量 + 45 唯一结构分组 + 63 档案 ID。
#[test]
fn groups_and_ids_vectors() {
    let dom9_sharp5_refs = vec![
        Some(music12::data::types::IntervalRef {
            itype: "maj",
            num: 3,
        }),
        Some(music12::data::types::IntervalRef {
            itype: "aug",
            num: 5,
        }),
        Some(music12::data::types::IntervalRef {
            itype: "min",
            num: 7,
        }),
        Some(music12::data::types::IntervalRef {
            itype: "maj",
            num: 9,
        }),
    ];
    let tags = derive_tags(&dom9_sharp5_refs);
    assert_eq!(tags, vec!["chord9", "dom", "altered", "sharp5"]);

    let sus2_refs = vec![
        Some(music12::data::types::IntervalRef {
            itype: "maj",
            num: 2,
        }),
        Some(music12::data::types::IntervalRef { itype: "p", num: 5 }),
    ];
    assert_eq!(derive_tags(&sus2_refs), vec!["sus", "ext5"]);

    // v6.0: 45 唯一结构 + 63 文化角色档案
    let ids = groups::ids();
    assert_eq!(ids.len(), 45);
    assert_eq!(ids[0], "NATURAL_MAJOR");
    assert_eq!(groups::profile_ids().len(), 63);

    // 组归属（兼容档案 ID 如 IONIAN / YA_YUE_YU）
    assert_eq!(groups::group_of("ALTERED"), vec!["MELODIC_MINOR"]);
    assert_eq!(groups::group_of("WHOLE_TONE"), vec!["SYMMETRIC_HEXATONIC"]);
    assert_eq!(groups::group_of("IONIAN"), vec!["DIATONIC"]);
    assert_eq!(groups::group_of("YA_YUE_YU"), vec!["DIATONIC"]);
    assert!(groups::group_of("NOPE").is_empty());

    // 组内 id 全在 45 定义表内且并集恰为 45（漂移防线）
    let defined: std::collections::HashSet<&str> = ids.into_iter().collect();
    let mut grouped = std::collections::HashSet::new();
    for (name, list) in groups::GROUPS {
        for id in *list {
            assert!(defined.contains(id), "group {} id {} undefined", name, id);
            assert!(grouped.insert(*id), "duplicate id {} in group {}", id, name);
        }
    }
    assert_eq!(grouped.len(), 45);
}

/// TS 探针向量：C7 面板缺五音 → omit [5]；加 b2/b3 → min [2,3]。
#[test]
fn transform_vectors() {
    let origin = OriginChordInfo {
        root_note_piano_key_id: 0,
        notes_panel: [(1, 0), (3, 4), (5, 7), (7, 10)].into_iter().collect(),
    };

    let omit5_transform = get_chord_transform_by_piano_key_ids(&origin, &[0, 4, 10]);
    assert_eq!(omit5_transform.omit, vec![5]);
    assert!(
        omit5_transform.min.is_empty()
            && omit5_transform.maj.is_empty()
            && omit5_transform.p.is_empty()
    );

    let flat_transform = get_chord_transform_by_piano_key_ids(&origin, &[0, 4, 7, 10, 1, 3]);
    assert!(flat_transform.omit.is_empty());
    assert_eq!(flat_transform.min, vec![2, 3]);

    let exact_transform = get_chord_transform_by_piano_key_ids(&origin, &[0, 4, 7, 10]);
    assert!(
        exact_transform.omit.is_empty()
            && exact_transform.min.is_empty()
            && exact_transform.maj.is_empty()
    );

    let sharp4_transform = get_chord_transform_by_piano_key_ids(&origin, &[0, 4, 7, 10, 6]);
    assert_eq!(sharp4_transform.aug, vec![4]);
}

/// 17 条常用池，抽样 |alter| ≤ 1；固定八度生效。
#[test]
fn normal_random_vectors() {
    let mut rng = Xorshift64::new(42);
    let cfg = RandomNoteConfig::default();
    for _ in 0..200 {
        let random_note = get_normal_random_note(&mut rng, &cfg).unwrap();
        assert!(
            random_note.alter() <= 1 && random_note.alter() >= -1,
            "alter out of range: {}",
            random_note.alter()
        );
    }
    let cfg5 = RandomNoteConfig {
        octave: Some(music12::note_methods::OctaveChoice::Value(5)),
        is_normal: None,
    };
    let octave5_note = get_normal_random_note(&mut rng, &cfg5).unwrap();
    assert_eq!(octave5_note.octave, 5);

    assert_eq!(chordformula::all_meta_list().len(), 97);
}
