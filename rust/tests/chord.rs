//! chord 模块 v6.0 三层架构与 18 原子骨架对拍测试（spec/04 §1–§9）。

use music12::chord::{Chord, SkeletonId, TriadSkeletonId, spelling_to_notes};

#[test]
fn test_18_skeletons_and_bijection() {
    let cmaj = Chord::new(0, SkeletonId::Maj3).unwrap();
    assert_eq!(cmaj.base_symbol(), "");
    assert_eq!(cmaj.cn_name(), "大三");
    assert_eq!(cmaj.skeleton_id(), SkeletonId::Maj3);
    assert_eq!(cmaj.triad_skeleton_id(), TriadSkeletonId::Maj3);
    assert!(cmaj.is_skeleton());
    assert!(!cmaj.has_decorations());
    assert_eq!(cmaj.matched_formula_id(), Some("maj3"));
    assert_eq!(cmaj.piano_key_ids(), vec![0, 4, 7]);
    assert_eq!(cmaj.key_mask(), 0x091);
    assert_eq!(cmaj.score_symbol(), "");
    assert_eq!(cmaj.notes_num(), 3);

    let amin7 = Chord::new(9, SkeletonId::Min7).unwrap();
    assert_eq!(amin7.piano_key_ids(), vec![9, 0, 4, 7]);
    assert_eq!(amin7.piano_key_ids_sorted(), vec![0, 4, 7, 9]);
    assert_eq!(amin7.score_symbol(), "m7");
    assert_eq!(amin7.matched_formula_id(), Some("min7"));

    let eb_dim7 = Chord::new(3, SkeletonId::Dim7).unwrap();
    assert_eq!(eb_dim7.piano_key_ids(), vec![3, 6, 9, 0]);
    assert_eq!(eb_dim7.score_symbol(), "°7");

    let ab_aug = Chord::new(8, SkeletonId::Aug3).unwrap();
    assert_eq!(ab_aug.piano_key_ids(), vec![8, 0, 4]);
    assert_eq!(ab_aug.score_symbol(), "+");

    let fs_minmaj7 = Chord::new(6, SkeletonId::MinMaj7).unwrap();
    assert_eq!(fs_minmaj7.piano_key_ids(), vec![6, 9, 1, 5]);
    assert_eq!(fs_minmaj7.score_symbol(), "mM7");

    // 97 预置词表对新建入口隐藏
    assert!(Chord::from_skeleton_str(0, "maj3b5").is_err());
    assert!(Chord::from_skeleton_str(0, "dom13").is_err());
    assert!(Chord::from_skeleton_str(0, "maj7#11").is_err());
}

#[test]
fn test_set_ext_and_two_tier_stripping() {
    // 顺序无关 set: ["#5", "b9"] ≡ ["b9", "#5"] -> dom7#5b9
    let mut a = Chord::new(0, SkeletonId::Dom7).unwrap();
    a.set(["#5", "b9"]).unwrap();
    let mut b = Chord::new(0, SkeletonId::Dom7).unwrap();
    b.set(["b9", "#5"]).unwrap();
    assert_eq!(a, b);
    assert_eq!(a.matched_formula_id(), Some("dom7#5b9"));
    assert_eq!(a.score_symbol(), "7#5b9");
    assert_eq!(a.piano_key_ids(), vec![0, 4, 8, 10, 1]);

    // 骨架升级：maj3.set(6) -> maj6
    let mut c6 = Chord::new(0, SkeletonId::Maj3).unwrap();
    c6.set(6).unwrap();
    assert_eq!(c6.skeleton_id(), SkeletonId::Maj6);
    assert!(c6.is_skeleton());
    assert_eq!(c6.score_symbol(), "6");

    // 高叠套餐 ext(13) + set("#11") -> dom13#11
    let mut c13s11 = Chord::new(0, SkeletonId::Dom7).unwrap();
    c13s11.ext(13).unwrap().set("#11").unwrap();
    assert_eq!(c13s11.skeleton_id(), SkeletonId::Dom7);
    assert_eq!(c13s11.matched_formula_id(), Some("dom13#11"));
    assert_eq!(c13s11.score_symbol(), "13#11");

    // 双层骨架剥离（不修改原实例）
    let skel = c13s11.to_skeleton();
    assert_eq!(skel.skeleton_id(), SkeletonId::Dom7);
    assert!(skel.is_skeleton());
    assert_eq!(skel.score_symbol(), "7");

    let triad = c13s11.to_triad_skeleton();
    assert_eq!(triad.skeleton_id(), SkeletonId::Maj3);
    assert!(triad.is_skeleton());
    assert_eq!(triad.score_symbol(), "");
    assert_eq!(c13s11.score_symbol(), "13#11");

    // sus4 挂留重归约
    let mut maj7_sus4 = Chord::new(0, SkeletonId::Maj7).unwrap();
    maj7_sus4.set_sus(4).unwrap();
    assert_eq!(maj7_sus4.skeleton_id(), SkeletonId::Maj7Sus4);
    assert_eq!(maj7_sus4.score_symbol(), "maj7sus4");

    // omit / unset / clear
    let mut maj7_omit5 = Chord::new(0, SkeletonId::Maj7).unwrap();
    maj7_omit5.set_omit(5).unwrap();
    assert_eq!(maj7_omit5.score_symbol(), "maj7(omit5)");
    assert_eq!(maj7_omit5.piano_key_ids(), vec![0, 4, 11]);
    maj7_omit5.unset(5).unwrap();
    assert!(maj7_omit5.is_skeleton());
    assert_eq!(maj7_omit5.score_symbol(), "maj7");

    // 冲突修饰与纯三音调用 ext 抛错
    let mut dom7 = Chord::new(0, SkeletonId::Dom7).unwrap();
    assert!(dom7.set(["b9", "#9"]).is_err());
    let mut maj3 = Chord::new(0, SkeletonId::Maj3).unwrap();
    assert!(maj3.ext(9).is_err());
}

#[test]
fn test_chord_spelling_layer3() {
    // Fm -> F, A♭, C
    let fm = Chord::new(5, SkeletonId::Min3).unwrap();
    let fm_sp = fm.get_preferred_spelling(None);
    assert_eq!(fm_sp.root_step, "F");
    assert_eq!(fm_sp.root_alter, 0);
    assert_eq!(
        fm_sp
            .notes
            .iter()
            .map(|n| (n.degree, n.step.as_str(), n.alter, n.octave_offset))
            .collect::<Vec<_>>(),
        vec![(1, "F", 0, 0), (3, "A", -1, 0), (5, "C", 0, 1)]
    );
    let fm_notes = spelling_to_notes(&fm_sp, 4).unwrap();
    assert_eq!(
        fm_notes.iter().map(|n| n.pitch_value()).collect::<Vec<_>>(),
        vec![53, 56, 60]
    );

    // Cdim7 -> C, E♭, G♭, B𝄫（绝不被 B♯dim7 篡夺）
    let cdim7 = Chord::new(0, SkeletonId::Dim7).unwrap();
    let cdim7_sp = cdim7.get_preferred_spelling(None);
    assert_eq!(cdim7_sp.root_step, "C");
    assert_eq!(cdim7_sp.notes[3].step, "B");
    assert_eq!(cdim7_sp.notes[3].alter, -2);
    assert!(cdim7_sp.is_theoretical);
    assert_eq!(cdim7_sp.enharmonic_root, None);

    // 键 6 dim7: F♯ 首选（0 重降），G♭ 理论（3 重降，建议 F♯）
    let pk6_dim7 = Chord::new(6, SkeletonId::Dim7).unwrap();
    let fs_sp = pk6_dim7.get_preferred_spelling(None);
    assert_eq!(fs_sp.root_step, "F");
    assert_eq!(fs_sp.root_alter, 1);
    assert_eq!(fs_sp.double_altered_num, 0);
    let gb_sp = pk6_dim7.get_spelling("G", Some(-1)).unwrap();
    assert_eq!(gb_sp.double_altered_num, 3);
    assert!(gb_sp.is_theoretical);
    assert_eq!(gb_sp.enharmonic_root, Some(("F".to_string(), 1)));

    // 键 8 aug3: A♭ 首选 (abs=1) vs G♯ 理论 (abs=4, 建议 A♭)
    let pk8_aug = Chord::new(8, SkeletonId::Aug3).unwrap();
    let ab_sp = pk8_aug.get_preferred_spelling(None);
    assert_eq!((ab_sp.root_step.as_str(), ab_sp.root_alter), ("A", -1));
    assert_eq!(ab_sp.abs_alter_sum, 1);
    let gs_sp = pk8_aug.get_spelling("G", Some(1)).unwrap();
    assert_eq!(gs_sp.abs_alter_sum, 4);
    assert_eq!(gs_sp.enharmonic_root, Some(("A".to_string(), -1)));

    // |alter| >= 3 超界淘汰抛错并附同键合法等音建议
    let e_dim7 = Chord::new(4, SkeletonId::Dim7).unwrap();
    let err = e_dim7.get_spelling("F", Some(-1)).unwrap_err();
    assert!(err.to_string().contains('E'));

    let b_dim7 = Chord::new(11, SkeletonId::Dim7).unwrap();
    let err = b_dim7.get_spelling("C", Some(-1)).unwrap_err();
    assert!(err.to_string().contains('B'));

    let c_aug3 = Chord::new(0, SkeletonId::Aug3).unwrap();
    let err = c_aug3.get_spelling("B", Some(1)).unwrap_err();
    assert!(err.to_string().contains('C'));

    let mut f_dom7s9 = Chord::new(5, SkeletonId::Dom7).unwrap();
    f_dom7s9.set("#9").unwrap();
    let err = f_dom7s9.get_spelling("E", Some(1)).unwrap_err();
    assert!(err.to_string().contains('F'));
}

#[test]
fn test_from_symbol_and_errors() {
    let c_maj7_s11 = Chord::from_symbol("Cmaj7#11").unwrap();
    assert_eq!(c_maj7_s11.root_piano_key_id(), 0);
    assert_eq!(c_maj7_s11.skeleton_id(), SkeletonId::Maj7);
    assert_eq!(c_maj7_s11.matched_formula_id(), Some("maj7#11"));
    assert_eq!(c_maj7_s11.piano_key_ids(), vec![0, 4, 7, 11, 6]);

    assert!(Chord::from_symbol("N.C.").is_err());
    assert!(Chord::from_symbol("X").is_err());
    assert!(Chord::from_symbol("C5").is_err());
    assert!(Chord::new(12, SkeletonId::Maj3).is_err());
}
