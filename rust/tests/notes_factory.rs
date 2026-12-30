//! notes 对偶反查族与 factory 四件套 v6.0 测试。

use music12::chord::SkeletonId;
use music12::factory::*;
use music12::notes::{
    DegreePositionConstraint, FindNotesInChordsOptions, FindNotesInScalesOptions, ScaleScope,
    find_notes_in_chords, find_notes_in_scales, find_scale_by_degree_positions,
};

#[test]
fn test_find_notes_in_chords() {
    // 单音 "C" 自动排除 C 根音
    let single = find_notes_in_chords("C", None).unwrap();
    assert!(!single.is_empty());
    assert!(single.iter().all(|r| r.root_piano_key_id != 0));
    let am = single
        .iter()
        .find(|r| r.chord_name == "Amin3")
        .expect("Amin3 contains C");
    assert_eq!(am.matched_notes[0].semitones, 3);
    assert_eq!(am.matched_notes[0].interval_type, "min");
    assert_eq!(am.matched_notes[0].interval_num, 3);
    assert_eq!(am.chord().unwrap().unwrap().skeleton_id(), SkeletonId::Min3);

    // 多音 ["C", "E"] 默认保留 C 根音
    let pair = find_notes_in_chords(["C", "E"], None).unwrap();
    assert!(pair.iter().any(|r| r.chord_name == "Cmaj3"));
    assert!(pair.iter().any(|r| r.chord_name == "Amin3"));

    // 歧义音名被拒
    assert!(find_notes_in_chords("C#", None).is_err());
    assert!(find_notes_in_chords(&[] as &[u8], None).is_err());
    assert!(
        find_notes_in_chords(
            "C",
            Some(&FindNotesInChordsOptions {
                formula_ids: Some(vec!["no_such_chord".into()]),
                ..Default::default()
            })
        )
        .is_err()
    );
}

#[test]
fn test_find_notes_in_scales() {
    // 默认 scope = majorMinor + 单音自动去自身根音 → 精确 12 条
    let single = find_notes_in_scales("C", None).unwrap();
    assert_eq!(single.len(), 12);
    assert!(single.iter().all(|r| r.root_piano_key_id != 0));

    // 多音 [0, 4, 7] 在 major 下命中 C 大调 (1/3/5)
    let results = find_notes_in_scales(
        [0, 4, 7],
        Some(&FindNotesInScalesOptions {
            scope: Some(ScaleScope::Major.into()),
            ..Default::default()
        }),
    )
    .unwrap();
    assert!(!results.is_empty());
    let c_maj = results
        .iter()
        .find(|r| r.root_piano_key_id == 0 && r.scale_mode_id == "NATURAL_MAJOR")
        .expect("C major in results");
    assert_eq!(c_maj.matched_notes[0].degree, 1);
    assert_eq!(c_maj.matched_notes[1].degree, 3);
    assert_eq!(c_maj.matched_notes[2].degree, 5);
    assert_eq!(c_maj.scale().unwrap().scale_mode_id(), "NATURAL_MAJOR");

    // 数组并集 scope
    let union = find_notes_in_scales(
        ["C", "E"],
        Some(&FindNotesInScalesOptions {
            scope: Some([ScaleScope::MajorMinor, ScaleScope::Pentatonic].into()),
            ..Default::default()
        }),
    )
    .unwrap();
    assert!(union.iter().any(|r| r.scale_mode_id == "GONG"));
    assert!(union.iter().any(|r| r.scale_mode_id == "NATURAL_MAJOR"));

    // 12 音全选无匹配
    let all = find_notes_in_scales(
        [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11],
        Some(&FindNotesInScalesOptions {
            scope: Some(ScaleScope::All.into()),
            ..Default::default()
        }),
    )
    .unwrap();
    assert!(all.is_empty());
}

#[test]
fn test_find_scale_by_degree_positions() {
    let matches = find_scale_by_degree_positions(
        &[
            DegreePositionConstraint {
                piano_key_id: 0,
                as_degree: 1,
            },
            DegreePositionConstraint {
                piano_key_id: 4,
                as_degree: 3,
            },
        ],
        None,
    )
    .unwrap();
    assert!(!matches.is_empty());
    assert!(
        matches
            .iter()
            .any(|entry| entry.root_piano_key_id == 0 && entry.scale_mode_id == "NATURAL_MAJOR")
    );
    assert!(
        matches
            .iter()
            .any(|entry| entry.root_piano_key_id == 0 && entry.scale_mode_id == "LYDIAN")
    );

    let r_min = find_scale_by_degree_positions(
        &[
            DegreePositionConstraint {
                piano_key_id: 0,
                as_degree: 1,
            },
            DegreePositionConstraint {
                piano_key_id: 3,
                as_degree: 3,
            },
        ],
        None,
    )
    .unwrap();
    assert!(r_min.iter().any(|e| e.scale_mode_id == "NATURAL_MINOR"));
    assert!(!r_min.iter().any(|e| e.scale_mode_id == "NATURAL_MAJOR"));

    // 复音程 10 归一到 3
    let r10 = find_scale_by_degree_positions(
        &[
            DegreePositionConstraint {
                piano_key_id: 0,
                as_degree: 1,
            },
            DegreePositionConstraint {
                piano_key_id: 4,
                as_degree: 10,
            },
        ],
        None,
    )
    .unwrap();
    assert!(
        r10.iter()
            .any(|e| e.root_piano_key_id == 0 && e.scale_mode_id == "NATURAL_MAJOR")
    );

    assert!(
        find_scale_by_degree_positions(&[], None)
            .unwrap()
            .is_empty()
    );
}

#[test]
fn test_factory_four() {
    let note_c = get_note("c", 0, 4).unwrap();
    assert_eq!(note_c.meta.step, "C");
    assert_eq!(note_c.octave, 4);
    let note_d = get_note_default_octave("D", -1).unwrap();
    assert_eq!(note_d.octave, 5);
    assert_eq!(
        get_note("H", 0, 4).unwrap_err().to_string(),
        "Invalid step."
    );
    assert_eq!(
        get_note("C", 3, 4).unwrap_err().to_string(),
        "Invalid alter."
    );

    let major_third = get_interval(" maj ", 3).unwrap();
    assert_eq!(major_third.semitone_gap, 4);

    let mut c_maj7_s11 = get_chord("C", 0, SkeletonId::Maj7).unwrap();
    c_maj7_s11.set("#11").unwrap();
    assert_eq!(c_maj7_s11.matched_formula_id(), Some("maj7#11"));
    assert_eq!(c_maj7_s11.piano_key_ids(), vec![0, 4, 7, 11, 6]);
    assert!(get_chord("H", 0, SkeletonId::Maj7).is_err());

    let c_major = get_scale("C", 0, " natural_major ").unwrap();
    assert_eq!(c_major.piano_key_ids(), &[0, 2, 4, 5, 7, 9, 11]);
    assert_eq!(c_major.get_preferred_spelling(None).alter_sum, 0);
    let c_minor = get_scale("C", 0, "NATURAL_MINOR").unwrap();
    assert_eq!(c_minor.get_preferred_spelling(None).alter_sum, -3);
    assert!(get_scale("Z", 0, "NATURAL_MAJOR").is_err());
}
