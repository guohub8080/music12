//! interval 模块行为对拍（基准向量来自 TS 实测7）。

use music12::interval::{
    EqualOptions, Interval, IntervalType, chinese_number, interval_by_comparing_notes,
    interval_by_semitone_gap, interval_degree_by_step, interval_slide_145, interval_slide_2367,
    is_pure_interval,
};
use music12::note::Note;

fn n(step: &str, alter: i8, octave: i32) -> Note {
    Note::new(step, alter, octave).expect("valid note")
}

fn iv(t: IntervalType, num: i32) -> Interval {
    Interval::new(t, num).expect("valid interval")
}

fn descs(list: &[Interval]) -> Vec<String> {
    list.iter()
        .map(|interval| interval.simple_description())
        .collect()
}

#[test]
fn test_new_interval_fields() {
    let perfect_octave = iv(IntervalType::P, 8);
    assert_eq!(
        (
            perfect_octave.num_within_octave,
            perfect_octave.logic_octave_gap,
            perfect_octave.fact_octave_gap
        ),
        (1, 1, 1)
    );
    assert_eq!(
        (
            perfect_octave.semitone_gap,
            perfect_octave.semitone_clock_position,
            perfect_octave.semitone_gap_within_octave
        ),
        (12, 0, 0)
    );

    let maj3 = iv(IntervalType::Maj, 3);
    assert_eq!(
        (maj3.semitone_gap, maj3.cn_prefix, maj3.is_natural),
        (4, "大", true)
    );

    let aug7 = iv(IntervalType::Aug, 7);
    assert_eq!(
        (
            aug7.semitone_gap,
            aug7.logic_octave_gap,
            aug7.fact_octave_gap
        ),
        (12, 0, 1)
    );
}

#[test]
fn test_simple_description() {
    assert_eq!(iv(IntervalType::P, 1).simple_description(), "纯一度");
    assert_eq!(iv(IntervalType::Maj, 3).simple_description(), "大三度");
    assert_eq!(iv(IntervalType::P, 15).simple_description(), "纯十五度");
    assert_eq!(iv(IntervalType::Maj, 10).simple_description(), "大十度");
    assert_eq!(iv(IntervalType::Aug, 22).simple_description(), "增二十二度");
    assert_eq!(chinese_number(22), "二十二");
}

#[test]
fn test_new_interval_errors() {
    assert!(Interval::new(IntervalType::P, 0).is_err());
    assert!(Interval::new(IntervalType::Maj, 1).is_err());
    // dim1 表内存在可构造（负音程），仅在 equal_intervals 中被拦
    assert!(Interval::new(IntervalType::Dim, 1).is_ok());
}

#[test]
fn test_equal_intervals() {
    let eq_p8 = descs(
        &iv(IntervalType::P, 8)
            .equal_intervals(EqualOptions::default())
            .unwrap(),
    );
    assert_eq!(eq_p8, ["纯八度", "减九度", "增七度"]);

    let eq_aug4 = descs(
        &iv(IntervalType::Aug, 4)
            .equal_intervals(EqualOptions::default())
            .unwrap(),
    );
    assert_eq!(eq_aug4, ["倍增三度", "增四度", "减五度", "倍减六度"]);

    let eq_p1 = descs(
        &iv(IntervalType::P, 1)
            .equal_intervals(EqualOptions::default())
            .unwrap(),
    );
    assert_eq!(eq_p1, ["纯一度", "减二度"]);

    let eq_min3 = descs(
        &iv(IntervalType::Min, 3)
            .equal_intervals(EqualOptions::default())
            .unwrap(),
    );
    assert_eq!(eq_min3, ["增二度", "小三度", "倍减四度"]);

    let self_ex = descs(
        &iv(IntervalType::Aug, 4)
            .equal_intervals(EqualOptions {
                exclude_self_type: true,
                ..Default::default()
            })
            .unwrap(),
    );
    assert_eq!(self_ex, ["倍增三度", "减五度", "倍减六度"]);

    let type_ex = iv(IntervalType::Aug, 4)
        .equal_intervals(EqualOptions {
            exclude_aug_dim: true,
            exclude_double_aug_dim: true,
            ..Default::default()
        })
        .unwrap();
    assert!(type_ex.is_empty());

    let p1_nat = descs(
        &iv(IntervalType::P, 1)
            .equal_intervals(EqualOptions {
                exclude_aug_dim: true,
                ..Default::default()
            })
            .unwrap(),
    );
    assert_eq!(p1_nat, ["纯一度"]);

    assert!(
        iv(IntervalType::Dim, 1)
            .equal_intervals(EqualOptions::default())
            .is_err()
    );
    assert!(
        iv(IntervalType::DimMinus, 2)
            .equal_intervals(EqualOptions::default())
            .is_err()
    );
}

#[test]
fn test_interval_by_semitone_gap() {
    let cases: &[(i32, &[&str])] = &[
        (0, &["纯一度"]),
        (1, &["小二度"]),
        (2, &["大二度"]),
        (6, &["增四度", "减五度"]), // 三全音两种自然拼写
        (7, &["纯五度"]),
        (12, &["纯八度"]),
        (13, &["小九度"]),
        (19, &["纯十二度"]),
        (24, &["纯十五度"]),
        (25, &["小十六度"]),
        (-7, &["纯五度"]),
    ];
    for (gap, want) in cases {
        assert_eq!(
            descs(&interval_by_semitone_gap(*gap)),
            want.to_vec(),
            "gap {gap}"
        );
    }
}

#[test]
fn test_interval_by_comparing_notes() {
    #[allow(clippy::type_complexity)]
    let cases: &[((&str, i8, i32), (&str, i8, i32), &str)] = &[
        (("C", 0, 4), ("C", 0, 4), "纯一度"),
        (("C", 0, 4), ("E", 0, 4), "大三度"),
        (("C", 0, 4), ("G", 0, 4), "纯五度"),
        (("C", 0, 4), ("B", 1, 3), "减二度"), // 等音 B♯3 ≡ C4
        (("C", 0, 4), ("C", -1, 4), "增一度"),
        (("C", 0, 4), ("D", -1, 4), "小二度"),
        (("C", 0, 4), ("D", -2, 4), "减二度"),
        (("C", 0, 4), ("B", -1, 3), "大二度"),
        (("C", 0, 4), ("D", 0, 5), "大九度"),
        (("C", 0, 4), ("B", 0, 3), "小二度"),
        (("E", -1, 4), ("C", -1, 5), "小六度"),
        (("C", 0, 4), ("B", -2, 3), "增二度"),
    ];
    for ((s1, a1, o1), (s2, a2, o2), want) in cases {
        let got = interval_by_comparing_notes(&n(s1, *a1, *o1), &n(s2, *a2, *o2))
            .expect("interval exists")
            .simple_description();
        assert_eq!(&got, want, "{}{} → {}", s1, o1, s2);
    }
}

#[test]
fn test_degree_and_pure() {
    assert_eq!(interval_degree_by_step("C", "A", true).unwrap(), 6);
    assert_eq!(interval_degree_by_step("C", "A", false).unwrap(), 3);
    assert_eq!(interval_degree_by_step("C", "C", true).unwrap(), 1);
    assert_eq!(interval_degree_by_step("C", "B", true).unwrap(), 7);

    let degrees = [1, 2, 3, 4, 5, 8, 9, 11, 12, 15];
    let want = [
        true, false, false, true, true, true, false, true, true, true,
    ];
    for (degree, expected) in degrees.iter().zip(want.iter()) {
        assert_eq!(
            is_pure_interval(*degree).unwrap(),
            *expected,
            "degree {degree}"
        );
    }
    assert!(is_pure_interval(0).is_err());
}

#[test]
fn test_interval_slide() {
    assert_eq!(
        interval_slide_145(IntervalType::P, 1).unwrap(),
        IntervalType::Aug
    );
    assert_eq!(
        interval_slide_145(IntervalType::P, 2).unwrap(),
        IntervalType::AugPlus
    );
    assert!(interval_slide_145(IntervalType::DimMinus, -1).is_err());
    assert_eq!(
        interval_slide_2367(IntervalType::Maj, -1).unwrap(),
        IntervalType::Min
    );
    assert_eq!(
        interval_slide_2367(IntervalType::Maj, 2).unwrap(),
        IntervalType::AugPlus
    );
    assert!(interval_slide_2367(IntervalType::Maj, 3).is_err());
}
