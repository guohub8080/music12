//! keysig 模块行为测试——向量基准 test/unit/key-signature.test.ts。

use music12::keysig::*;

#[test]
fn alter_step_list() {
    let cases: [(i32, Vec<&str>); 9] = [
        (1, vec!["F"]),
        (2, vec!["F", "C"]),
        (3, vec!["F", "C", "G"]),
        (7, vec!["F", "C", "G", "D", "A", "E", "B"]),
        (-1, vec!["B"]),
        (-2, vec!["B", "E"]),
        (-3, vec!["B", "E", "A"]),
        (-7, vec!["B", "E", "A", "D", "G", "C", "F"]),
        (0, vec![]),
    ];
    for (num, want) in cases {
        assert_eq!(alter_step_list_by_num(num).unwrap(), want, "num {}", num);
    }
    assert_eq!(
        alter_step_list_by_num(8).unwrap_err().to_string(),
        "Invalid num: must be between -7 and 7."
    );
    assert!(alter_step_list_by_num(-8).is_err());
}

#[test]
fn scale_by_stave_alters_vectors() {
    let zero_alters = scale_by_stave_alters(0).unwrap();
    assert_eq!(zero_alters.len(), 2);
    assert_eq!(zero_alters[0].raw_note_step, "C");
    assert_eq!(zero_alters[0].mode, "major");
    assert_eq!(zero_alters[1].raw_note_step, "A");
    assert_eq!(zero_alters[1].mode, "minor");
    assert_eq!(scale_by_stave_alters(1).unwrap().len(), 2);
    assert_eq!(scale_by_stave_alters(6).unwrap().len(), 2);
    let seven_alters = scale_by_stave_alters(7).unwrap();
    assert!(
        seven_alters
            .iter()
            .any(|row| row.raw_note_step == "C" && row.raw_note_alter == 1 && row.mode == "major")
    );
    let minus7_alters = scale_by_stave_alters(-7).unwrap();
    assert!(
        minus7_alters
            .iter()
            .any(|row| row.raw_note_step == "C" && row.raw_note_alter == -1 && row.mode == "major")
    );
    assert_eq!(
        scale_by_stave_alters(8).unwrap_err().to_string(),
        "Invalid staveAlter: must be between -7 and 7."
    );
    assert!(scale_by_stave_alters(-8).is_err());
}

#[test]
fn stave_alter_by_note_vectors() {
    let cases: [(&str, i32, &str, i32); 10] = [
        ("C", 0, "major", 0),
        ("G", 0, "major", 1),
        ("F", 0, "major", -1),
        ("F", 1, "major", 6),
        ("G", 1, "minor", 5),
        ("C", 1, "major", 7),
        ("B", -1, "major", -2),
        ("E", -1, "major", -3),
        ("A", -1, "major", -4),
        ("C", -1, "major", -7),
    ];
    for (step, alter, mode, want) in cases {
        let rows = stave_alter_by_note(step, alter).unwrap();
        let found = rows.iter().any(|row| {
            row.raw_note_step == step
                && row.raw_note_alter as i32 == alter
                && row.mode == mode
                && row.raw_stave_alters as i32 == want
        });
        assert!(found, "{}{} {} sig {}", step, alter, mode, want);
    }
    assert!(stave_alter_by_note("H", 0).is_err());
}

#[test]
fn circle_navigation() {
    let a_minor = relative_minor("C", 0).unwrap();
    assert_eq!(
        (a_minor.step, a_minor.alter, a_minor.stave_alters),
        ("A", 0, 0)
    );
    let c_major = relative_major("A", 0).unwrap();
    assert_eq!((c_major.step, c_major.stave_alters), ("C", 0));
    let e_major = relative_major("C", 1).unwrap();
    assert_eq!(
        (e_major.step, e_major.alter, e_major.stave_alters),
        ("E", 0, 4)
    );
    let b_sharp_minor = relative_minor("D", 1).unwrap();
    assert_eq!(
        (
            b_sharp_minor.step,
            b_sharp_minor.alter,
            b_sharp_minor.stave_alters
        ),
        ("B", 1, 9)
    );
    let d_flat = enharmonic_key("C", 1).unwrap();
    assert_eq!((d_flat.step, d_flat.alter), ("D", -1));
    let c_flat = enharmonic_key("B", 0).unwrap();
    assert_eq!((c_flat.step, c_flat.alter), ("C", -1));
    let e_enharmonic = enharmonic_key("E", 0).unwrap();
    assert_eq!((e_enharmonic.step, e_enharmonic.alter), ("F", -1));
    let (dom, sub) = neighbor_keys("C", 0).unwrap();
    assert_eq!((dom.step, dom.stave_alters), ("G", 1));
    assert_eq!((sub.step, sub.stave_alters), ("F", -1));
}

#[test]
fn key_signature_distance_vectors() {
    let c_point = KeyPoint {
        step: "C",
        alter: 0,
    };
    let a_point = KeyPoint {
        step: "A",
        alter: 0,
    };
    let g_point = KeyPoint {
        step: "G",
        alter: 0,
    };
    let e_flat_point = KeyPoint {
        step: "E",
        alter: -1,
    };
    let c_flat_point = KeyPoint {
        step: "C",
        alter: -1,
    };
    assert_eq!(key_signature_distance(c_point, a_point).unwrap(), 3);
    assert_eq!(key_signature_distance(c_point, g_point).unwrap(), 1);
    assert_eq!(
        key_signature_distance_with_direction(c_point, e_flat_point, false).unwrap(),
        3
    );
    assert_eq!(key_signature_distance(c_point, e_flat_point).unwrap(), 9);
    assert_eq!(
        key_signature_distance_with_direction(c_point, c_flat_point, false).unwrap(),
        7
    );
    assert_eq!(key_signature_distance(c_point, c_flat_point).unwrap(), 5);
    assert_eq!(key_signature_distance(c_point, c_point).unwrap(), 0);
    assert_eq!(
        key_signature_distance_with_direction(g_point, c_point, false).unwrap(),
        1
    );
    assert!(relative_minor("H", 0).is_err());
    assert!(
        key_signature_distance(
            KeyPoint {
                step: "C",
                alter: 3
            },
            g_point
        )
        .is_err()
    );
}
