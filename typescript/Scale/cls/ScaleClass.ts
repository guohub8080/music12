import { defaultTo } from "es-toolkit/compat"
import { isNil, isNotNil } from "es-toolkit/predicate"
import { rotate } from "@common/keyMask"
import { ScaleError } from "@common/processError/errorTypes"
import type { T_AlterValue, T_NoteStep } from "@common/static/NOTE_TYPES"
import {
  SCALE_MODE_META_MAP,
  SCALE_MODE_PROFILES,
  SCALE_PROFILE_MAP,
} from "@scale-mode/static/scale-mode-data"
import {
  resolveScaleModeId,
  resolveScaleProfileId,
} from "@scale-mode/methods/resolveScaleModeId"
import type {
  I_ScaleModeMeta,
  I_ScaleProfile,
  T_ScaleDegreeNum,
  T_ScaleModeId,
  T_ScaleModeInput,
  T_ScaleProfileId,
  T_ScaleTonicQuality,
} from "@scale-mode/static/types"
import type { I_ChordFindResult } from "@find/findChord"
import cls_getScaleDegreeChord3 from "./classFn/cls_getScaleDegreeChord3"
import cls_getScaleDegreeChord7 from "./classFn/cls_getScaleDegreeChord7"
import cls_getNoteByIntervalNum from "./classFn/cls_getNoteByIntervalNum"
import {
  computeScaleSpellingForRoot,
  computeScaleSpellings,
  selectPreferredScaleSpelling,
  type I_ScaleSpelling,
} from "./classFn/cls_getScaleSpelling"

/**
 * Scale —— v6.0 音阶第二层（客观琴键合成层）与第三层（ScaleSpelling）下探入口
 *
 * - 纯由第一层 45 唯一 ScaleMode 半音模板实时合成，零实例大表依赖、永不因记谱超界报错。
 * - 构造兼容 45 唯一结构 ID、63 文化档案 ID 与古典上下行便利别名。
 * - 五线谱音名拼写与变音统计统一归位至第三层 getSpellings / getPreferredSpelling / getSpelling。
 */
export class Scale {
  /** 根音钢琴键 ID (0–11) */
  public readonly rootPianoKeyId: number
  /** 45 个唯一客观音程结构 ID 之一 */
  public readonly scaleModeId: T_ScaleModeId
  /** 当前激活档案 ID（63 个之一） */
  public readonly profileId: T_ScaleProfileId
  /** 第一层调式半音模板元数据 */
  public readonly mode: I_ScaleModeMeta
  /** 当前激活的文化与音级角色档案卡 */
  public readonly profile: I_ScaleProfile
  /** 该结构名下全部 1:N 文化与音级角色档案卡 */
  public readonly profiles: readonly I_ScaleProfile[]
  /** 度数序紧凑键集（五声 5 个 / 六声 6 个 / 七声 7 个） */
  public readonly pianoKeyIds: readonly number[]
  /** 音高类数值升序键集 */
  public readonly pianoKeyIdsSorted: readonly number[]
  /** 12-bit 键位掩码 rotate(mode.baseKeyMask, rootPianoKeyId) */
  public readonly keyMask: number
  /** 1–7 度 → 琴键 0–11（缺度为 null） */
  public readonly degreeToPianoKeyId: Record<T_ScaleDegreeNum, number | null>
  /** 琴键 0–11 → 1–7 度（非调内键为 null） */
  public readonly pianoKeyIdToDegree: Record<number, T_ScaleDegreeNum | null>
  /** 1–7 度相对自然大调同度的半音差（槽 0 恒 0，缺度为 null） */
  public readonly degreeAlterations: readonly (number | null)[]

  #spellingsCache: readonly I_ScaleSpelling[] | undefined

  constructor(rootPianoKeyId: number, modeOrProfileId: T_ScaleModeInput) {
    if (
      !Number.isInteger(rootPianoKeyId) ||
      rootPianoKeyId < 0 ||
      rootPianoKeyId > 11
    ) {
      throw new RangeError("rootPianoKeyId must be between 0 and 11")
    }

    const canonicalModeId = resolveScaleModeId(modeOrProfileId)
    const activeProfileId = resolveScaleProfileId(modeOrProfileId)

    this.rootPianoKeyId = rootPianoKeyId
    this.scaleModeId = canonicalModeId
    this.profileId = activeProfileId
    this.mode = SCALE_MODE_META_MAP[canonicalModeId]
    this.profile = SCALE_PROFILE_MAP[activeProfileId]
    this.profiles = SCALE_MODE_PROFILES[canonicalModeId]

    const ids: number[] = []
    const d2pk: Record<T_ScaleDegreeNum, number | null> = {
      1: null,
      2: null,
      3: null,
      4: null,
      5: null,
      6: null,
      7: null,
    }
    const pk2d: Record<number, T_ScaleDegreeNum | null> = {
      0: null,
      1: null,
      2: null,
      3: null,
      4: null,
      5: null,
      6: null,
      7: null,
      8: null,
      9: null,
      10: null,
      11: null,
    }

    for (let d = 1; d <= 7; d++) {
      const deg = d as T_ScaleDegreeNum
      const semi = this.mode.degreeSemitones[d - 1]
      if (isNil(semi)) {
        d2pk[deg] = null
      } else {
        const pk = (rootPianoKeyId + semi) % 12
        ids.push(pk)
        d2pk[deg] = pk
        pk2d[pk] = deg
      }
    }

    this.pianoKeyIds = ids
    this.pianoKeyIdsSorted = [...ids].sort((a, b) => a - b)
    this.keyMask = rotate(this.mode.baseKeyMask, rootPianoKeyId)
    this.degreeToPianoKeyId = d2pk
    this.pianoKeyIdToDegree = pk2d
    this.degreeAlterations = this.mode.degreeAlterations
  }

  // ==================== 第二层派生属性 ====================

  /** 当前激活档案中文/通用名 */
  public get modeName(): string {
    return this.profile.cnName
  }

  /** 一级主和弦性质（major | minor | halfdim7 | dim7） */
  public get tonicQuality(): T_ScaleTonicQuality {
    return this.mode.tonicQuality
  }

  /** 顺阶三和弦全列表（1–7 级，每级取根音等于该级键位的首读法 chordName；缺度跳过） */
  public get chord3OfDegreesList(): string[] {
    return this.#getDegreeChordNames(3)
  }

  /** 顺阶七和弦全列表（1–7 级，每级取根音等于该级键位的首读法 chordName；缺度跳过） */
  public get chord7OfDegreesList(): string[] {
    return this.#getDegreeChordNames(7)
  }

  #getDegreeChordNames(which: 3 | 7): string[] {
    const out: string[] = []
    for (let d = 1; d <= 7; d++) {
      const deg = d as T_ScaleDegreeNum
      const rootKey = this.degreeToPianoKeyId[deg]
      if (isNil(rootKey)) continue
      const results =
        which === 3
          ? this.getScaleDegreeChord3(deg)
          : this.getScaleDegreeChord7(deg)
      const first = results.find(r => r.rootPianoKeyId === rootKey)
      if (isNotNil(first)) out.push(first.chordName)
    }
    return out
  }

  // ==================== 第二层度数与键位查询 ====================

  /** 检查指定钢琴键是否在调内 */
  public hasPianoKeyId(pianoKeyId: number): boolean {
    return isNotNil(this.pianoKeyIdToDegree[pianoKeyId])
  }

  /** 获取指定钢琴键在调式中的级数（1–7），调外返回 null */
  public getDegreeByPianoKeyId(pianoKeyId: number): T_ScaleDegreeNum | null {
    const degree = this.pianoKeyIdToDegree[pianoKeyId]
    return isNotNil(degree) ? degree : null
  }

  /** 获取指定钢琴键的级数及相对自然大调同度的半音差，调外返回 null */
  public getDegreeAndAlter(
    pianoKeyId: number,
  ): { degree: T_ScaleDegreeNum; alter: number } | null {
    const degree = this.pianoKeyIdToDegree[pianoKeyId]
    if (isNil(degree)) return null
    return {
      degree,
      alter: defaultTo(this.degreeAlterations[degree - 1], 0),
    }
  }

  /** 获取指定级数的钢琴键 ID（1–7）；缺度或越界显式抛 ScaleError */
  public getPianoKeyIdByDegree(degree: number): number {
    const pianoKeyId = this.degreeToPianoKeyId[degree as T_ScaleDegreeNum]
    if (isNil(pianoKeyId)) {
      throw new ScaleError(`Degree ${degree} not found in scale`)
    }
    return pianoKeyId
  }

  /** 获取指定级数相对自然大调同度的半音差，缺度返回 0 */
  public getAlterByDegree(degree: number): number {
    if (degree < 1 || degree > 7) return 0
    return defaultTo(this.degreeAlterations[degree - 1], 0)
  }

  /** 按度数（支持跨八度复音程如 9）取第二层键位与八度；缺度返回 null */
  public getNoteByIntervalNum(
    num: number,
  ): { pianoKeyId: number; octave: number } | null {
    return cls_getNoteByIntervalNum(this, num)
  }

  // ==================== 顺阶和弦 ====================

  /** 获取指定音级的顺阶三和弦（向上单调递增 MIDI 调用 findChord，原位读法排前） */
  public getScaleDegreeChord3(scaleDegree: number): I_ChordFindResult[] {
    return cls_getScaleDegreeChord3(this, scaleDegree)
  }

  /** 获取指定音级的顺阶七和弦（向上单调递增 MIDI 调用 findChord，原位读法排前） */
  public getScaleDegreeChord7(scaleDegree: number): I_ChordFindResult[] {
    return cls_getScaleDegreeChord7(this, scaleDegree)
  }

  // ==================== 第三层：五线谱音名拼写（ScaleSpelling） ====================

  /**
   * 枚举当前 rootPianoKeyId 下全部 21 个 |rootAlter| <= 1 候选根音拼写，
   * 剔除 |alter| >= 3 方案，以 isNormal 为第 0 排序键按最简序排列并缓存。
   */
  public getSpellings(): readonly I_ScaleSpelling[] {
    if (isNil(this.#spellingsCache)) {
      this.#spellingsCache = computeScaleSpellings(
        this.mode,
        this.rootPianoKeyId,
      )
    }
    return this.#spellingsCache
  }

  /** 返回最实用的首选五线谱音阶拼写（同级打平时按 prefer 决胜，默认 "flat"） */
  public getPreferredSpelling(prefer?: "flat" | "sharp"): I_ScaleSpelling {
    return selectPreferredScaleSpelling(
      this.rootPianoKeyId,
      this.getSpellings(),
      defaultTo(prefer, "flat"),
    )
  }

  /**
   * 指定根音音名获取第三层拼写（接受全部 35 个 |rootAlter| <= 2 根音）；
   * 键位不符或任一度需 |alter| >= 3 时显式抛 ScaleError 并附同键合法等音建议。
   */
  public getSpelling(
    step: T_NoteStep,
    alter?: T_AlterValue,
  ): I_ScaleSpelling {
    return computeScaleSpellingForRoot(
      this.mode,
      this.rootPianoKeyId,
      this.getSpellings(),
      step,
      alter,
    )
  }
}

export default Scale
