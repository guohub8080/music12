//! radix 进制家族向量（镜像 test/unit/radix.test.ts + JSDoc 示例）。

use music12::radix::{
    Base7Radix, Base12Radix, IntervalRadix, Radix, ScaleRadix, SemitoneRadix, StepRadix,
    get_index_by_step,
};

fn pair(name: &str, got: (i32, i32), want: (i32, i32)) {
    assert_eq!(got, want, "{}: got {:?} want {:?}", name, got, want);
}

#[test]
fn base7_vectors() {
    pair("b7(0)", Base7Radix::new(0).radix.digit_pair(), (0, 0));
    pair("b7(1)", Base7Radix::new(1).radix.digit_pair(), (0, 1));
    pair("b7(6)", Base7Radix::new(6).radix.digit_pair(), (0, 6));
    pair("b7(7)", Base7Radix::new(7).radix.digit_pair(), (1, 0));
    pair("b7(13)", Base7Radix::new(13).radix.digit_pair(), (1, 6));
    pair("b7(14)", Base7Radix::new(14).radix.digit_pair(), (2, 0));
    pair("b7(20)", Base7Radix::new(20).radix.digit_pair(), (2, 6));

    let base = Base7Radix::new(0);
    pair("add1", base.add(1).radix.digit_pair(), (0, 1));
    pair("add7", base.add(7).radix.digit_pair(), (1, 0));
    pair("add8", base.add(8).radix.digit_pair(), (1, 1));

    // JSDoc：-13 → [-2, 1]
    pair("neg13", Radix::new(-13, 7).digit_pair(), (-2, 1));
    // JSDoc：13/12 → [1,1]
    pair("pos13", Radix::new(13, 12).digit_pair(), (1, 1));
}

#[test]
fn interval_radix_vectors() {
    let ir1 = IntervalRadix::new(1).unwrap();
    pair("iv1", ir1.digit_pair(), (0, 1));
    assert_eq!((ir1.interval_num(), ir1.base10()), (1, 1));
    let ir7 = IntervalRadix::new(7).unwrap();
    pair("iv7", ir7.digit_pair(), (0, 7));
    let ir8 = IntervalRadix::new(8).unwrap();
    pair("iv8", ir8.digit_pair(), (1, 1));
    let ir15 = IntervalRadix::new(15).unwrap();
    pair("iv15", ir15.digit_pair(), (2, 1));
    let ir22 = IntervalRadix::new(22).unwrap();
    assert_eq!(
        (
            ir22.octave(),
            ir22.interval_num_within_octave(),
            ir22.interval_num()
        ),
        (3, 1, 22)
    );
    assert!(IntervalRadix::new(0).is_err());
    assert!(IntervalRadix::new(-1).is_err());
}

#[test]
fn scale_radix_vectors() {
    let sr1 = ScaleRadix::new(1).unwrap();
    pair("sr1", sr1.digit_pair(), (0, 1));
    let sr7 = ScaleRadix::new(7).unwrap();
    pair("sr7", sr7.digit_pair(), (0, 7));
    let sr8 = ScaleRadix::new(8).unwrap();
    assert_eq!(
        (sr8.octave(), sr8.scale_degree(), sr8.total_scale_degrees()),
        (1, 1, 8)
    );
    let sr15 = ScaleRadix::new(15).unwrap();
    pair("sr15", sr15.digit_pair(), (2, 1));
    let sr22 = ScaleRadix::new(22).unwrap();
    assert_eq!(
        (
            sr22.octave(),
            sr22.scale_degree(),
            sr22.total_scale_degrees()
        ),
        (3, 1, 22)
    );

    // add：VII+1 跨八度；I+7 跨八度
    let degree7_plus1 = ScaleRadix::new(7).unwrap().add(1).unwrap();
    assert_eq!(
        (
            degree7_plus1.scale_degree(),
            degree7_plus1.octave(),
            degree7_plus1.total_scale_degrees()
        ),
        (1, 1, 8)
    );
    let degree1_plus7 = ScaleRadix::new(1).unwrap().add(7).unwrap();
    assert_eq!(
        (degree1_plus7.scale_degree(), degree1_plus7.octave()),
        (1, 1)
    );
    assert!(ScaleRadix::new(0).is_err());
    assert!(ScaleRadix::new(-1).is_err());
}

#[test]
fn interval_scale_parity_vectors() {
    for interval_num in 1..=15 {
        let interval_radix = IntervalRadix::new(interval_num).unwrap();
        let scale_radix = ScaleRadix::new(interval_num).unwrap();
        assert_eq!(
            interval_radix.digit_pair(),
            scale_radix.digit_pair(),
            "i={}",
            interval_num
        );
        assert_eq!(interval_radix.base10(), interval_num);
        assert_eq!(scale_radix.base10(), interval_num);
    }
}

#[test]
fn step_radix_vectors() {
    let from_array_step = StepRadix::from_array_step(4, "C").unwrap();
    assert_eq!(
        (
            from_array_step.octave(),
            from_array_step.step(),
            from_array_step.step_id()
        ),
        (4, "C", 0)
    );

    let from_array_index = StepRadix::from_array_index(3, 6);
    assert_eq!(
        (from_array_index.step(), from_array_index.octave()),
        ("B", 3)
    );

    // C→G 同八度 = 5 度
    let c_step = StepRadix::from_step("C").unwrap();
    let g_step = StepRadix::from_step("G").unwrap();
    assert_eq!(c_step.get_interval_gap(g_step).unwrap().interval_num(), 5);

    // C4→D5 = 9 度
    let c4_step = StepRadix::from_array_index(4, 0);
    let d5_step = StepRadix::from_array_index(5, 1);
    let ninth = c4_step.get_interval_gap(d5_step).unwrap();
    assert_eq!((ninth.interval_num(), ninth.octave()), (9, 1));

    // 无效字母
    assert!(StepRadix::from_step("H").is_err());
    assert_eq!(
        StepRadix::from_array_step(4, "X").unwrap_err().to_string(),
        "Invalid step name."
    );

    // add 跨八度
    let e4_step = StepRadix::from_array_index(4, 2);
    let f5_step = e4_step.add(7);
    assert_eq!((f5_step.step(), f5_step.octave()), ("E", 5));

    // 字母表
    assert_eq!(get_index_by_step("D").unwrap(), 1);
    assert_eq!(
        get_index_by_step("X").unwrap_err().to_string(),
        "Invalid step: X"
    );
}

#[test]
fn semitone_radix_vectors() {
    // JSDoc：semitone 26 → octave 2, location 2
    let semitone = SemitoneRadix::new(26);
    assert_eq!((semitone.octave(), semitone.location()), (2, 2));
    assert_eq!(
        (
            SemitoneRadix::new(12).octave(),
            SemitoneRadix::new(12).location()
        ),
        (1, 0)
    );
    assert_eq!(
        (
            SemitoneRadix::new(11).octave(),
            SemitoneRadix::new(11).location()
        ),
        (0, 11)
    );
    assert_eq!(
        (
            SemitoneRadix::new(0).octave(),
            SemitoneRadix::new(0).location()
        ),
        (0, 0)
    );
}

#[test]
fn from_array_errors_vectors() {
    assert_eq!(
        Radix::from_array(&[1], 7).unwrap_err().to_string(),
        "Array length must be 2."
    );
    assert!(Base7Radix::from_array(&[1, 2, 3]).is_err());
    assert!(Base12Radix::from_array(&[]).is_err());

    // 正常构造
    assert_eq!(Base12Radix::from_array(&[1, 5]).unwrap().base10(), 17);
    assert_eq!(Base7Radix::from_array(&[2, 3]).unwrap().base10(), 17);

    // getGap
    let ten = Base7Radix::new(10);
    let three = Base7Radix::new(3);
    assert_eq!(three.get_gap(ten), 7);
}
