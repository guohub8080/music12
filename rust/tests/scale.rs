//! scale 模块 v6.0 三层架构（45 ScaleMode + 63 ScaleProfile -> Scale -> ScaleSpelling）行为测试。

use music12::error::Music12Error;
use music12::scale::*;
use music12::scalemode::*;

fn cm() -> Scale {
    Scale::new(0, "NATURAL_MAJOR").unwrap()
}

#[test]
fn basic_layer2_vectors() {
    let scale = cm();
    assert_eq!(scale.scale_mode_id(), "NATURAL_MAJOR");
    assert_eq!(scale.profile_id(), "NATURAL_MAJOR");
    assert_eq!(scale.piano_key_ids(), &[0, 2, 4, 5, 7, 9, 11]);
    assert_eq!(scale.piano_key_ids_sorted(), &[0, 2, 4, 5, 7, 9, 11]);
    assert_eq!(scale.key_mask(), 0xab5);
    assert_eq!(scale.mode_name(), "自然大调");
    assert_eq!(scale.tonic_quality(), "major");
    assert_eq!(scale.degree_to_piano_key_id()[4], Some(7));
    assert_eq!(scale.get_degree_by_piano_key_id(4), Some(3));
    assert_eq!(scale.get_degree_by_piano_key_id(1), None);
    assert!(scale.has_piano_key_id(4));
    assert!(!scale.has_piano_key_id(1));
    assert_eq!(scale.get_degree_and_alter(4), Some((3, 0)));
    assert_eq!(
        scale.get_piano_key_id_by_degree(8).unwrap_err().to_string(),
        "Degree 8 not found in scale"
    );

    // 档案 ID 构造：IONIAN 共享 NATURAL_MAJOR 唯一结构但激活 IONIAN 档案
    let ionian = Scale::new(0, "IONIAN").unwrap();
    assert_eq!(ionian.scale_mode_id(), "NATURAL_MAJOR");
    assert_eq!(ionian.profile_id(), "IONIAN");
    assert_eq!(ionian.mode_name(), "Ionian");
    assert_eq!(ionian.profiles().len(), 4);
}

#[test]
fn scale_profiles_cultural_roles() {
    // NATURAL_MAJOR vs IONIAN vs QING_YUE_GONG vs YA_YUE_ZHI
    let nat_maj = get_scale_profile_by_id("NATURAL_MAJOR").unwrap();
    assert_eq!(nat_maj.scale_system(), Some(ScaleSystem::WesternTonal));
    assert_eq!(
        nat_maj.degree_profile(7).unwrap().role,
        ScaleDegreeRole::Leading
    );
    assert_eq!(nat_maj.degree_profile(7).unwrap().tendency_to, Some(1));

    let ionian = get_scale_profile_by_id("IONIAN").unwrap();
    assert_eq!(ionian.scale_system(), Some(ScaleSystem::WesternModal));
    assert_eq!(
        ionian.degree_profile(7).unwrap().role,
        ScaleDegreeRole::Pillar
    );
    assert_eq!(
        ionian.degree_profile(4).unwrap().role,
        ScaleDegreeRole::Characteristic
    );

    let qing_gong = get_scale_profile_by_id("QING_YUE_GONG").unwrap();
    assert_eq!(qing_gong.scale_system(), Some(ScaleSystem::ChineseQingyue));
    assert_eq!(
        qing_gong.degree_profile(4).unwrap().role,
        ScaleDegreeRole::Passing
    );
    assert_eq!(qing_gong.degree_profile(4).unwrap().label, Some("清角"));
    assert_eq!(qing_gong.degree_profile(4).unwrap().tendency_to, Some(3));
    assert_eq!(
        qing_gong.degree_profile(7).unwrap().role,
        ScaleDegreeRole::Passing
    );
    assert_eq!(qing_gong.degree_profile(7).unwrap().label, Some("变宫"));
    assert_eq!(qing_gong.degree_profile(7).unwrap().tendency_to, Some(1));

    // DORIAN vs YA_YUE_YU (6 度 emphasis vs passing 对立)
    let dorian = get_scale_profile_by_id("DORIAN").unwrap();
    assert_eq!(
        dorian.degree_profile(6).unwrap().role,
        ScaleDegreeRole::Characteristic
    );
    let ya_yu = get_scale_profile_by_id("YA_YUE_YU").unwrap();
    assert_eq!(ya_yu.canonical_mode_id, "DORIAN");
    assert_eq!(
        ya_yu.degree_profile(6).unwrap().role,
        ScaleDegreeRole::Passing
    );
    assert_eq!(ya_yu.degree_profile(6).unwrap().tendency_to, Some(7));
    assert_eq!(
        ya_yu.degree_profile(2).unwrap().role,
        ScaleDegreeRole::Passing
    );
    assert_eq!(ya_yu.degree_profile(2).unwrap().tendency_to, Some(3));

    // 古典上下行便利别名
    assert_eq!(
        resolve_scale_mode_id("MELODIC_MINOR").unwrap(),
        "MELODIC_MINOR_ASCENDING"
    );
    assert_eq!(
        resolve_scale_mode_id("MELODIC_MINOR_DESCENDING").unwrap(),
        "NATURAL_MINOR"
    );
    assert_eq!(
        resolve_scale_mode_id("MELODIC_MAJOR_ASCENDING").unwrap(),
        "NATURAL_MAJOR"
    );
}

#[test]
fn chord_lists_and_diatonic_chords() {
    let scale = cm();
    assert_eq!(
        scale.chord3_of_degrees_list().unwrap(),
        vec![
            "Cmaj3", "Dmin3", "Emin3", "Fmaj3", "Gmaj3", "Amin3", "Bdim3"
        ]
    );
    assert_eq!(
        scale.chord7_of_degrees_list().unwrap(),
        vec![
            "Cmaj7",
            "Dmin7",
            "Emin7",
            "Fmaj7",
            "Gdom7",
            "Amin7",
            "Bhalfdim7"
        ]
    );
    let fifth_degree = scale.get_scale_degree_chord7(5).unwrap();
    assert_eq!(fifth_degree[0].entry.formula_id, "dom7");
    assert_eq!(fifth_degree[0].root_piano_key_id, 7);
    assert_eq!(fifth_degree[0].chord_name, "Gdom7");
    assert!(fifth_degree[0].is_root_position);
    assert_eq!(fifth_degree[1].entry.formula_id, "spset-german_sixth");
    assert!(!fifth_degree[1].is_root_position);

    let seventh_degree = scale.get_scale_degree_chord7(7).unwrap();
    assert_eq!(seventh_degree[0].chord_name, "Bhalfdim7");
    assert!(seventh_degree[0].is_root_position);
    assert_eq!(seventh_degree[1].chord_name, "Dmin6");
    assert!(!seventh_degree[1].is_root_position);

    assert_eq!(
        scale.get_scale_degree_chord3(9).unwrap_err().to_string(),
        "scaleDegree must be between 1 and 7"
    );
}

#[test]
fn pentatonic_gong_and_interval_num() {
    let gong = Scale::new(0, "GONG").unwrap();
    assert_eq!(gong.piano_key_ids(), &[0, 2, 4, 7, 9]);
    assert_eq!(gong.degree_to_piano_key_id()[3], None);
    assert_eq!(gong.get_note_by_interval_num(4), None);
    assert_eq!(gong.get_note_by_interval_num(7), None);
    assert_eq!(gong.get_note_by_interval_num(8), Some((0, 1)));
    assert_eq!(
        gong.get_piano_key_id_by_degree(4).unwrap_err().to_string(),
        "Degree 4 not found in scale"
    );
    assert_eq!(
        gong.chord3_of_degrees_list().unwrap(),
        vec!["Cmaj6", "Ddom7sus4", "Edom7sus4", "Gsus4add6", "Adom7sus4"]
    );

    let scale = cm();
    assert_eq!(scale.get_note_by_interval_num(9), Some((2, 1)));
    assert_eq!(scale.get_note_by_interval_num(15), Some((0, 2)));
    assert_eq!(scale.get_note_by_interval_num(-6), Some((0, -1)));
}

#[test]
fn layer3_scale_spelling_and_triple_accidental_rejection() {
    // 键 1 自然大调：D♭ 首选 (-5) vs C♯ (+7, theoretical, enharmonic_root = D♭)
    let pk1_maj = Scale::new(1, "NATURAL_MAJOR").unwrap();
    let db_sp = pk1_maj.get_preferred_spelling(None);
    assert_eq!((db_sp.root_step.as_str(), db_sp.root_alter), ("D", -1));
    assert_eq!(db_sp.alter_sum, -5);
    assert_eq!(db_sp.abs_alter_sum, 5);
    assert_eq!(db_sp.key_signature, -5);
    assert!(!db_sp.is_theoretical);

    let cs_sp = pk1_maj.get_spelling("C", Some(1)).unwrap();
    assert_eq!(cs_sp.alter_sum, 7);
    assert_eq!(cs_sp.alter_direction_sum, 7);
    assert!(cs_sp.is_theoretical);
    assert_eq!(cs_sp.enharmonic_root, Some(("D".to_string(), -1)));

    // G♯ LYDIAN：max |alter| = 2，合法理论调（9♯），不抛错！
    let pk8_lyd = Scale::new(8, "LYDIAN").unwrap();
    let gs_lyd = pk8_lyd.get_spelling("G", Some(1)).unwrap();
    assert_eq!(gs_lyd.alter_sum, 9);
    assert_eq!(gs_lyd.double_altered_num, 2);
    assert!(gs_lyd.is_theoretical);
    assert_eq!(gs_lyd.enharmonic_root, Some(("A".to_string(), -1)));

    // 白键 B LYDIAN 不被异名 C♭ LYDIAN 篡夺首选
    let b_lyd = Scale::new(11, "LYDIAN").unwrap();
    let b_pref = b_lyd.get_preferred_spelling(None);
    assert_eq!((b_pref.root_step.as_str(), b_pref.root_alter), ("B", 0));

    // 三重升降超界（|alter| >= 3）显式抛 TheoreticalKey 并附同键合法等音建议
    let wt_10 = Scale::new(10, "WHOLE_TONE").unwrap();
    let err = wt_10.get_spelling("A", Some(1)).unwrap_err();
    assert!(matches!(err, Music12Error::TheoreticalKey(_)));
    assert!(err.to_string().contains("B♭"));

    let lyd_s2s6_10 = Scale::new(10, "LYDIAN_SHARP2_SHARP6").unwrap();
    let err = lyd_s2s6_10.get_spelling("A", Some(1)).unwrap_err();
    assert!(err.to_string().contains("B♭"));

    let lyd_9 = Scale::new(9, "LYDIAN").unwrap();
    let err = lyd_9.get_spelling("G", Some(2)).unwrap_err();
    assert!(err.to_string().contains('A'));

    let loc_bb7_4 = Scale::new(4, "LOCRIAN_DOUBLE_FLAT7").unwrap();
    let err = loc_bb7_4.get_spelling("F", Some(-1)).unwrap_err();
    assert!(err.to_string().contains('E'));

    let alt_4 = Scale::new(4, "ALTERED").unwrap();
    let err = alt_4.get_spelling("F", Some(-1)).unwrap_err();
    assert!(err.to_string().contains('E'));
}

#[test]
fn errors_and_mode_key_helpers() {
    assert_eq!(
        Scale::new(12, "NATURAL_MAJOR").unwrap_err().to_string(),
        "rootPianoKeyId must be between 0 and 11"
    );
    assert!(Scale::new(0, "NOPE").is_err());

    assert_eq!(mode_name_by_mode_key("MAJ").unwrap(), "自然大调");
    assert_eq!(mode_name_by_mode_key("ION").unwrap(), "Ionian");
    assert_eq!(mode_name_by_mode_key("DORIAN").unwrap(), "Dorian");
    assert_eq!(mode_type_by_mode_key("MIN").unwrap(), "minor");
    assert_eq!(resolve_mode_key("CY").unwrap(), "YU");
    assert_eq!(
        mode_name_by_mode_key("XX").unwrap_err().to_string(),
        "Invalid modeKey: \"XX\"."
    );
}
