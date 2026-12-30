//! fifth 模块行为测试——向量基准 test/unit/fifth-circle.test.ts。

use music12::error::Music12Error;
use music12::fifth::*;

#[test]
fn alter_to_location() {
    let cases = [(0, 0), (1, 1), (-1, 11), (-3, 9), (7, 7), (-7, 5)];
    for (alter, want) in cases {
        let circle = fifth_circle_by_alter(alter).unwrap();
        assert_eq!(circle.location(), want, "alter {}", alter);
        assert_eq!(circle.radix_base(), 12);
    }
}

#[test]
fn theoretical_key_sentinel() {
    let cases = [(9, -3), (8, -4), (11, -1), (12, 0), (-10, 2), (-8, 4)];
    for (alter, enharmonic) in cases {
        let err = fifth_circle_by_alter(alter).unwrap_err();
        assert!(matches!(err, Music12Error::TheoreticalKey(_)));
        let msg = err.to_string();
        assert!(
            msg.contains("enharmonic practical signature"),
            "alter {}: {}",
            alter,
            msg
        );
        assert!(
            msg.contains(&enharmonic.to_string()),
            "alter {}: {}",
            alter,
            msg
        );
    }
}

/// 哨兵防线存档测试（spec 固化的历史 bug 教训）：12 行理论调 circle_id=-1
/// 是墓碑标记；消费端防线在 fifth_circle_by_alter，数据表从未错过。
#[test]
fn fifth_sentinel_documented() {
    let mut sentinels = 0;
    let mut replaced = 0;
    for row in music12::data::FIFTH {
        if row.raw_stave_alters.abs() >= 8 {
            sentinels += 1;
            assert_eq!(row.circle_id, -1, "|alter|≥8 row must be sentinel");
            assert!(row.is_tonic_replaced);
        }
        if row.is_tonic_replaced {
            replaced += 1;
        }
    }
    assert_eq!(sentinels, 12);
    assert!(replaced >= sentinels);
    assert_eq!(music12::data::FIFTH.len(), 42);
}

#[test]
fn no_circle_found() {
    assert!(
        fifth_circle_by_alter(20)
            .unwrap_err()
            .to_string()
            .contains("No circle found")
    );
    assert!(
        fifth_circle_by_alter(-20)
            .unwrap_err()
            .to_string()
            .contains("No circle found")
    );
}

#[test]
fn move_wrap() {
    let eleventh = CircleOfFifths::new(11);
    assert_eq!(eleventh.move_by(1).location(), 0);
    assert_eq!(eleventh.move_by(2).location(), 1);
    assert_eq!(eleventh.move_by(1).circle_number(), 1);
    assert_eq!(eleventh.move_by(0).base10(), 11);
}

#[test]
fn circles_and_normal_step() {
    let origin = CircleOfFifths::new(0);
    assert!(!origin.maj_circle().is_empty());
    assert_eq!(origin.min_circle()[0].raw_note_step, "A");
    assert!(origin.current().len() >= 2);
    assert_eq!(normal_major_step(0).unwrap(), "C");
    assert_eq!(normal_major_step(1).unwrap(), "G");
    assert_eq!(normal_major_step(11).unwrap(), "F");
    assert!(normal_major_step(99).is_err());
}
