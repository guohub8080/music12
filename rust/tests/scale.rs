//! scale 模块行为测试——向量基准来自 TS 探针（ts-dev/probe-scale.ts7）。

use music12::scale::*;

fn cm() -> Scale {
    Scale::new(0, "NATURAL_MAJOR").unwrap()
}

#[test]
fn basic_vectors() {
    let scale = cm();
    assert_eq!(scale.piano_key_ids(), &[0, 2, 4, 5, 7, 9, 11]);
    assert_eq!(scale.mode_name(), "自然大调");
    assert_eq!(scale.scale_type(), "major");
    assert_eq!(scale.simple_description(), "C4,D4,E4,F4,G4,A4,B4");
    assert_eq!(scale.degree_to_piano_key_id(5), Some(7));
    assert_eq!(scale.piano_key_id_to_degree(4), Some(3));
    assert_eq!(scale.piano_key_id_to_degree(1), None);
    assert_eq!(scale.natural_notes_num(), 6);
    assert_eq!(scale.altered_notes_num(), 0);
    assert_eq!(scale.sharp_or_flat_notes_num(), 0);
    assert_eq!(scale.double_sharp_or_flat_notes_num(), 0);
    assert!(!scale.is_tonic_replaced());
    assert!(scale.has_piano_key_id(4));
    assert!(!scale.has_piano_key_id(1));
    assert_eq!(scale.degree_and_alter(4), Some((3, 0)));
    assert_eq!(
        scale.piano_key_id_by_degree(8).unwrap_err(),
        "Degree 8 not found in scale"
    );
}

#[test]
fn chord_lists() {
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
    let fifth_degree = scale.scale_degree_chord7(5).unwrap();
    if let music12::find::FindResult::Chord(chord_reading) = &fifth_degree[0] {
        assert_eq!(chord_reading.entry.formula_id, "dom7");
        assert_eq!(chord_reading.entry.piano_key_id_root, 7);
        assert_eq!(chord_reading.chord_name, "Gdom7");
    } else {
        panic!("expected chord");
    }
    if let music12::find::FindResult::Chord(c) = &fifth_degree[1] {
        assert_eq!(c.entry.formula_id, "spset-german_sixth");
    } else {
        panic!("expected chord");
    }
    assert_eq!(
        scale.scale_degree_chord3(9).err().unwrap(),
        "scaleDegree must be between 1 and 7"
    );
}

#[test]
fn pentatonic_gong() {
    let gong = Scale::new(0, "GONG").unwrap();
    assert_eq!(gong.piano_key_ids(), &[0, 2, 4, 7, 9]);
    assert_eq!(gong.degree_to_piano_key_id(4), None);
    assert_eq!(gong.note_by_interval_num(4), None);
    assert_eq!(gong.note_by_interval_num(7), None);
    assert_eq!(gong.note_by_interval_num(8), Some((0, 1)));
    assert_eq!(
        gong.note_by_degree(4).err().unwrap(),
        "Degree 4 not found in scale"
    );
    assert_eq!(
        gong.chord3_of_degrees_list().unwrap(),
        vec!["Cmaj3add6", "Ddom7sus4", "Edom7sus4", "Gsus2", "Amin3"]
    );
    let scale = cm();
    assert_eq!(scale.note_by_interval_num(9), Some((2, 1)));
}

#[test]
fn interval_num_negative_wraps_js_way() {
    let scale = cm();
    assert_eq!(scale.note_by_interval_num(15), Some((0, 2)));
    assert_eq!(scale.note_by_interval_num(-6), Some((0, -1))); // JS: ((-7)%7)+1=1 → 度 1，offset floor(-7/7)=-1
}

#[test]
fn spelling_and_alter_sums() {
    let c_sharp_major = Scale::new(1, "NATURAL_MAJOR").unwrap();
    assert_eq!(c_sharp_major.get_alter_sum("C", None).unwrap(), 7);
    assert_eq!(c_sharp_major.get_alter_sum("D", None).unwrap(), -5);
    assert_eq!(c_sharp_major.get_alter_sum("D", Some(-1)).unwrap(), -5);
    assert_eq!(c_sharp_major.get_alter_times_sum("C", None).unwrap(), 7);
    assert_eq!(
        c_sharp_major
            .get_equal_root_note("C", None)
            .unwrap()
            .simple_description(),
        "D\u{266d}4"
    );
    assert!(c_sharp_major.get_alter_sum("E", None).is_err());
    let e_flat_major = Scale::new(3, "NATURAL_MAJOR").unwrap();
    assert_eq!(e_flat_major.get_alter_sum("D", None).unwrap(), 9);
    assert!(e_flat_major.get_alter_sum("E", Some(0)).is_err());
    assert_eq!(e_flat_major.get_alter_sum("E", Some(-1)).unwrap(), -3);
}

#[test]
fn errors() {
    assert_eq!(
        Scale::new(12, "NATURAL_MAJOR").err().unwrap(),
        "rootPianoKeyId must be between 0 and 11"
    );
    assert_eq!(
        Scale::new(0, "NOPE").err().unwrap(),
        "Scale not found: rootPianoKeyId=0, scaleModeId=NOPE"
    );
}

#[test]
fn mode_key_helpers() {
    assert_eq!(mode_name_by_mode_key("MAJ").unwrap(), "自然大调");
    assert_eq!(mode_name_by_mode_key("DORIAN").unwrap(), "Dorian");
    assert_eq!(mode_type_by_mode_key("MIN").unwrap(), "minor");
    assert_eq!(resolve_mode_key("CY").unwrap(), "YU");
    let err = mode_name_by_mode_key("XX").unwrap_err();
    assert_eq!(err, "Invalid modeKey: \"XX\".");
    assert_eq!(
        scale_mode_meta_by_id("NOPE").err().unwrap(),
        "Scale mode not found: NOPE"
    );
    assert_eq!(scale_mode_meta_by_id("GONG").unwrap().len(), 12);
    let scale = cm();
    assert_eq!(scale.root_notes().len(), 1);
    assert_eq!(
        scale.note_by_degree(3).unwrap()[0].simple_description(),
        "E4"
    );
}
