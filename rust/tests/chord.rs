//! chord 模块对拍测试——基准向量全部来自 TS 实测探针
//! （ts-dev/probe-chord.ts / probe-chord2.ts7，已删）。

use music12::chord::Chord;

fn ids(chord: &Chord) -> Vec<i32> {
    chord.piano_key_ids().expect("piano_key_ids")
}

#[test]
fn test_basic_formulas() {
    let dom7_sharp5 = Chord::new(0, "maj3").unwrap();
    assert_eq!(dom7_sharp5.base_symbol(), "");
    assert_eq!(dom7_sharp5.cn_name(), "大三");
    assert_eq!(dom7_sharp5.chord_formula_id(), "maj3");
    assert!(!dom7_sharp5.is_transformed());
    assert_eq!(ids(&dom7_sharp5), vec![0, 4, 7]);
    assert_eq!(dom7_sharp5.score_symbol(), "");
    assert_eq!(dom7_sharp5.simple_description().unwrap(), "C4,E4,G4");
    assert_eq!(dom7_sharp5.notes_num().unwrap(), 3);

    let min7 = Chord::new(9, "min7").unwrap();
    assert_eq!(ids(&min7), vec![9, 0, 4, 7]);
    assert_eq!(min7.piano_key_ids_sorted().unwrap(), vec![0, 4, 7, 9]);
    assert_eq!(min7.score_symbol(), "m7");

    let dim7 = Chord::new(3, "dim7").unwrap();
    assert_eq!(ids(&dim7), vec![3, 6, 9, 0]);
    assert_eq!(dim7.score_symbol(), "°7");

    let aug3 = Chord::new(8, "aug3").unwrap();
    assert_eq!(ids(&aug3), vec![8, 0, 4]);
    assert_eq!(aug3.score_symbol(), "+");

    let dom13 = Chord::new(10, "dom13").unwrap();
    assert_eq!(ids(&dom13), vec![10, 2, 5, 8, 0, 3, 7]);
    assert_eq!(dom13.score_symbol(), "13");

    let maj7s11 = Chord::new(1, "maj7#11").unwrap();
    assert_eq!(ids(&maj7s11), vec![1, 5, 8, 0, 7]);

    let minmaj7 = Chord::new(6, "minmaj7").unwrap();
    assert_eq!(ids(&minmaj7), vec![6, 9, 1, 5]);
    assert_eq!(minmaj7.score_symbol(), "mM7");

    let s6sus4 = Chord::new(0, "6sus4").unwrap();
    assert_eq!(ids(&s6sus4), vec![0, 5, 7, 9]);

    let add_s11 = Chord::new(0, "add#11").unwrap();
    assert_eq!(ids(&add_s11), vec![0, 4, 7, 6]);
}

#[test]
fn test_transforms() {
    // #5 + b9 → 7(add9;#5)：min 值与 aug 值各归其桶
    let mut dom7_sharp5 = Chord::new(0, "dom7").unwrap();
    dom7_sharp5.set("#5").unwrap();
    dom7_sharp5.set("b9").unwrap();
    let panel: Vec<(i32, String)> = dom7_sharp5.interval_panel().into_iter().collect();
    assert_eq!(
        panel,
        vec![
            (3, "maj".to_string()),
            (5, "aug".to_string()),
            (7, "min".to_string()),
            (9, "min".to_string())
        ]
    );
    assert_eq!(ids(&dom7_sharp5), vec![0, 4, 8, 10, 1]);
    assert_eq!(dom7_sharp5.score_symbol(), "7(add9;#5)");

    let mut dom7_sharp2 = Chord::new(0, "dom7").unwrap();
    dom7_sharp2.set("2#").unwrap();
    assert_eq!(dom7_sharp2.score_symbol(), "7(#2)");
    assert_eq!(ids(&dom7_sharp2), vec![0, 3, 4, 7, 10]);

    let mut dom7_add2 = Chord::new(0, "dom7").unwrap();
    dom7_add2.set("B2").unwrap();
    assert_eq!(dom7_add2.score_symbol(), "7(add2)");
    assert_eq!(ids(&dom7_add2), vec![0, 1, 4, 7, 10]);

    let mut maj7_omit5 = Chord::new(0, "maj7").unwrap();
    maj7_omit5.set_omit(5);
    assert_eq!(maj7_omit5.score_symbol(), "M7(omit5)");
    assert_eq!(ids(&maj7_omit5), vec![0, 4, 11]);

    // sus4：baseSymbol 被丢弃（TS 实测行为）
    let mut dom7_sus4 = Chord::new(0, "dom7").unwrap();
    dom7_sus4.set_sus(4);
    assert_eq!(dom7_sus4.score_symbol(), "sus4");
    assert_eq!(ids(&dom7_sus4), vec![0, 5, 7, 10]);

    let mut maj3_sus2 = Chord::new(0, "maj3").unwrap();
    maj3_sus2.set_sus(2);
    assert_eq!(maj3_sus2.score_symbol(), "sus2");
    assert_eq!(ids(&maj3_sus2), vec![0, 2, 7]);

    let mut dom7_sus2_add4 = Chord::new(0, "dom7").unwrap();
    dom7_sus2_add4.set_sus(2);
    dom7_sus2_add4.set_num(4);
    assert_eq!(dom7_sus2_add4.score_symbol(), "sus2(add4)");
    assert_eq!(ids(&dom7_sus2_add4), vec![0, 2, 5, 7, 10]);

    let mut maj3_add7 = Chord::new(0, "maj3").unwrap();
    maj3_add7.set_num(7);
    assert_eq!(maj3_add7.score_symbol(), "(add7)");
    assert_eq!(ids(&maj3_add7), vec![0, 4, 7, 11]);

    let mut maj3_add2 = Chord::new(0, "maj3").unwrap();
    maj3_add2.set_num(2);
    assert_eq!(maj3_add2.score_symbol(), "(add2)");

    // b3 替换 → (add3)（min 值也进 adds 桶）
    let mut maj3_flat3 = Chord::new(0, "maj3").unwrap();
    maj3_flat3.set("b3").unwrap();
    assert_eq!(maj3_flat3.score_symbol(), "(add3)");
    assert_eq!(ids(&maj3_flat3), vec![0, 3, 7]);

    let mut dom7_add9_11_13 = Chord::new(0, "dom7").unwrap();
    dom7_add9_11_13.set_num(9);
    dom7_add9_11_13.set_num(11);
    dom7_add9_11_13.set_num(13);
    assert_eq!(dom7_add9_11_13.score_symbol(), "7(add9,11,13)");
    assert_eq!(ids(&dom7_add9_11_13), vec![0, 4, 7, 10, 2, 5, 9]);

    let mut min7_sharp11 = Chord::new(5, "min7").unwrap();
    min7_sharp11.set("#11").unwrap();
    assert_eq!(min7_sharp11.score_symbol(), "m7(#11)");
    assert_eq!(ids(&min7_sharp11), vec![5, 8, 0, 3, 11]);
    assert_eq!(
        min7_sharp11.simple_description().unwrap(),
        "F4,G♯4,C4,D♯4,B4"
    );

    let mut dom7_sharp5_omit5 = Chord::new(0, "dom7").unwrap();
    dom7_sharp5_omit5.set("#5").unwrap();
    dom7_sharp5_omit5.set("b9").unwrap();
    dom7_sharp5_omit5.set_omit(5);
    assert_eq!(dom7_sharp5_omit5.score_symbol(), "7(add9;omit5)");
    assert_eq!(ids(&dom7_sharp5_omit5), vec![0, 4, 10, 1]);
    dom7_sharp5_omit5.clear_transform();
    assert!(!dom7_sharp5_omit5.is_transformed());
    assert_eq!(dom7_sharp5_omit5.score_symbol(), "7");
    assert_eq!(ids(&dom7_sharp5_omit5), vec![0, 4, 7, 10]);
}

#[test]
fn test_edge_semantics() {
    // set(8) 数字路径：无校验、静默 no-op
    let mut dom7_sharp5 = Chord::new(0, "maj3").unwrap();
    dom7_sharp5.set_num(8);
    assert!(!dom7_sharp5.is_transformed());
    assert_eq!(dom7_sharp5.score_symbol(), "");
    assert_eq!(ids(&dom7_sharp5), vec![0, 4, 7]);

    // omit(8)：动态键照写 → (omit8)
    let mut dom7_sharp2 = Chord::new(0, "maj3").unwrap();
    dom7_sharp2.set_omit(8);
    assert!(dom7_sharp2.is_transformed());
    assert_eq!(dom7_sharp2.score_symbol(), "(omit8)");
    assert_eq!(ids(&dom7_sharp2), vec![0, 4, 7]);

    // set_sus(5)：无校验，5≠2 → 5 度记 p
    let mut dom7_add2 = Chord::new(0, "dom7").unwrap();
    dom7_add2.set_sus(5);
    assert_eq!(dom7_add2.score_symbol(), "7(add5;omit3)");
    assert_eq!(ids(&dom7_add2), vec![0, 7, 10]);

    let mut maj7_omit5 = Chord::new(0, "maj3").unwrap();
    maj7_omit5.set("13").unwrap();
    assert_eq!(maj7_omit5.score_symbol(), "(add13)");

    let mut dom7_sus4 = Chord::new(0, "maj3").unwrap();
    dom7_sus4.set("#13").unwrap();
    assert_eq!(
        dom7_sus4.interval_panel().get(&13).map(String::as_str),
        Some("aug")
    );
    assert_eq!(ids(&dom7_sus4), vec![0, 4, 7, 10]);

    let maj3_sus2 = Chord::new(0, "maj3").unwrap();
    let roots = maj3_sus2.get_root_notes(3);
    assert_eq!(roots.len(), 1);
    assert_eq!(roots[0].simple_description(), "C3");
}

#[test]
fn test_errors() {
    let error = Chord::new(12, "maj3").unwrap_err();
    assert_eq!(error.0, "rootPianoKeyId must be between 0 and 11");
    let error = Chord::new(-1, "maj3").unwrap_err();
    assert_eq!(error.0, "rootPianoKeyId must be between 0 and 11");
    let error = Chord::new(0, "xxx").unwrap_err();
    assert_eq!(error.0, "Chord formula metadata not found: \"xxx\"");
    let mut dom7_sharp5 = Chord::new(0, "maj3").unwrap();
    let error = dom7_sharp5.set("1").unwrap_err();
    assert_eq!(error.0, "Invalid degree: 1");
    let error = dom7_sharp5.set("x").unwrap_err();
    assert_eq!(error.0, "Invalid degree input: \"x\"");
    let error = dom7_sharp5.set("").unwrap_err();
    assert_eq!(error.0, "Invalid degree input: \"\"");
}
