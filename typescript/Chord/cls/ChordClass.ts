import { defaultTo, some, uniq } from "es-toolkit/compat"
import { isNil, isNotNil } from "es-toolkit/predicate"
import { keyMaskFromIds } from "@common/keyMask"
import { ChordError } from "@common/processError/errorTypes"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import type { T_AlterValue, T_NoteStep } from "@common/static/NOTE_TYPES"
import { Interval } from "@interval/cls/IntervalClass"
import {
  CHORD_DEGREES,
  SKELETON_DEGREE_MAP,
  SKELETON_TO_TRIAD_MAP,
  decomposeIntervalPanel,
  isTriadSkeletonId,
  type T_ChordIntervalNum,
  type T_SkeletonId,
  type T_TriadSkeletonId,
} from "@chord-formula/static/deriveSkeleton"
import {
  CHORD_FORMULA_META_MAP,
  matchChordFormulaBySkeleton,
} from "@chord-formula/static/chord-formula-data"
import type { T_ChordFormulaId } from "@chord-formula/static/types"
import type { I_FindChordConfig, I_FindResult } from "@find/findChord"
import { cls_initChord } from "./classFn/cls_initChord"
import { parseChordDegreeInput } from "./classFn/cls_setChordDegree"
import { cls_getIntervalPanel } from "./classFn/cls_getIntervalPanel"
import { cls_getScoreSymbol } from "./classFn/cls_getScoreSymbol"
import { cls_findChord } from "./classFn/cls_findChord"
import {
  computeChordSpellingForRoot,
  computeChordSpellings,
  selectPreferredChordSpelling,
  type I_ChordSpelling,
} from "./classFn/cls_getChordSpelling"
import {
  EMPTY_TRANSFORM_PANEL,
  type I_ChordIntervalPanel,
  type I_TransformPanel,
  type T_ChordDegreeInput,
} from "../static/types"
import {
  parseChordSymbol,
  type I_ParsedChordSymbol,
} from "../methods/parseChordSymbol"

const VALID_DEGREE_SET = new Set<number>(CHORD_DEGREES)

/**
 * Chord —— v6.0 三层镜像模型（18 原子骨架 + 装饰面板 → 第二层客观琴键 → 第三层 ChordSpelling）
 */
export class Chord {
  public readonly rootPianoKeyId: number

  #skeletonId: T_SkeletonId
  #decorations: I_TransformPanel

  constructor(rootPianoKeyId: number, skeletonId: T_SkeletonId) {
    if (
      !Number.isInteger(rootPianoKeyId) ||
      rootPianoKeyId < 0 ||
      rootPianoKeyId > 11
    ) {
      throw new RangeError("rootPianoKeyId must be between 0 and 11")
    }
    const initMeta = cls_initChord(skeletonId)
    this.rootPianoKeyId = rootPianoKeyId
    this.#skeletonId = initMeta.skeletonId
    this.#decorations = { ...EMPTY_TRANSFORM_PANEL }
  }

  /**
   * 从已解析的 I_ParsedChordSymbol 还原 Chord（power / no_chord / unknown 返回 null）
   */
  public static fromParsed(parsed: I_ParsedChordSymbol): Chord | null {
    if (
      parsed.kind !== "chord" ||
      isNil(parsed.rootPianoKeyId) ||
      isNil(parsed.skeletonId)
    ) {
      return null
    }
    const chord = new Chord(parsed.rootPianoKeyId, parsed.skeletonId)
    chord.#decorations = { ...parsed.decorations }
    return chord
  }

  /**
   * 直接由乐谱和弦符号构造 Chord（如 Chord.fromSymbol("C(b5)")、Chord.fromSymbol("Cmaj7#11")）
   */
  public static fromSymbol(symbol: string): Chord {
    const parsed = parseChordSymbol(symbol)
    const chord = Chord.fromParsed(parsed)
    if (isNil(chord)) {
      throw new ChordError(
        `Cannot construct tertian Chord from symbol "${symbol}" (kind=${parsed.kind}).`,
      )
    }
    return chord
  }

  /**
   * 应用有效音程面板并重归约为唯一规范态 (skeletonId, decorations)
   */
  #applyEffectivePanel(
    nextPanel: I_ChordIntervalPanel,
    fallbackSkeletonId: T_SkeletonId,
  ): void {
    const decomp = decomposeIntervalPanel(nextPanel, fallbackSkeletonId)
    this.#skeletonId = decomp.skeletonId
    const nextDecorations: I_TransformPanel = { ...EMPTY_TRANSFORM_PANEL }
    for (const deg of CHORD_DEGREES) {
      const val = decomp.decorations[`${deg}`]
      if (isNotNil(val)) {
        nextDecorations[deg] = val
      }
    }
    this.#decorations = nextDecorations
  }

  // ==================== 骨架与词典认亲属性 ====================

  /** 当前 18 原子功能骨架 ID */
  public get skeletonId(): T_SkeletonId {
    return this.#skeletonId
  }

  /** 当前 6 三音/挂留根基骨架 ID */
  public get triadSkeletonId(): T_TriadSkeletonId {
    return SKELETON_TO_TRIAD_MAP[this.#skeletonId]
  }

  /** 是否为不含任何装饰的纯骨架和弦 */
  public get isSkeleton(): boolean {
    return !this.hasDecorations
  }

  /** 是否携带装饰/变音/省略 */
  public get hasDecorations(): boolean {
    return some(this.#decorations, v => isNotNil(v))
  }

  /** 兼容别名：等价于 hasDecorations */
  public get isTransformed(): boolean {
    return this.hasDecorations
  }

  /** 当前相对 skeletonId 的规范装饰面板 */
  public get decorations(): I_TransformPanel {
    return { ...this.#decorations }
  }

  /** 兼容别名：等价于 decorations */
  public get transformPanel(): I_TransformPanel {
    return { ...this.#decorations }
  }

  /** O(1) 逆查内部 97 词典命中 ID（表外自创组合返回 null） */
  public get matchedFormulaId(): T_ChordFormulaId | null {
    const hit = matchChordFormulaBySkeleton(this.#skeletonId, this.#decorations)
    return isNotNil(hit) ? hit.chordFormulaId : null
  }

  /** 当前骨架的基础记谱符号（不受 decorations 影响） */
  public get baseSymbol(): string {
    return CHORD_FORMULA_META_MAP[this.#skeletonId].scoreDisplay
  }

  /** 当前骨架的基础音程列表（不受 decorations 影响） */
  public get baseIntervalList(): [T_IntervalType, number][] {
    return CHORD_FORMULA_META_MAP[this.#skeletonId].intervalList
  }

  /** 和弦中文名（命中内部 97 词典时取传统名如“大三减五”，表外组合自动合成） */
  public get cnName(): string {
    const hit = matchChordFormulaBySkeleton(this.#skeletonId, this.#decorations)
    if (isNotNil(hit)) return hit.cnName
    const skelCn = CHORD_FORMULA_META_MAP[this.#skeletonId].cnName
    const dyn = cls_getScoreSymbol("", this.#decorations)
    return `${skelCn}${dyn}`
  }

  /** 最终记谱后缀（不含根音）：命中 97 词典直出紧凑 scoreDisplay，表外组合动态拼括号 */
  public get scoreSymbol(): string {
    const hit = matchChordFormulaBySkeleton(this.#skeletonId, this.#decorations)
    if (isNotNil(hit)) return hit.scoreDisplay
    return cls_getScoreSymbol(this.baseSymbol, this.#decorations)
  }

  // ==================== 装饰、高叠延伸与剥离方法 ====================

  public set(...inputs: T_ChordDegreeInput[]): this {
    if (inputs.length === 0) {
      throw new ChordError("set() requires at least one degree input.")
    }
    const seen = new Map<T_ChordIntervalNum, T_IntervalType>()
    for (const raw of inputs) {
      const { degree, intervalType } = parseChordDegreeInput(raw)
      const prev = seen.get(degree)
      if (isNotNil(prev) && prev !== intervalType) {
        throw new ChordError(
          `Conflicting alterations on degree ${degree} in a single set() call.`,
        )
      }
      seen.set(degree, intervalType)
    }

    const nextPanel: I_ChordIntervalPanel = { ...this.intervalPanel }
    for (const [deg, itv] of seen.entries()) {
      nextPanel[deg] = itv
    }
    this.#applyEffectivePanel(nextPanel, this.#skeletonId)
    return this
  }

  public ext(extension: 9 | 11 | 13): this {
    if (extension !== 9 && extension !== 11 && extension !== 13) {
      throw new ChordError(
        `ext() only accepts 9, 11, or 13 (got ${String(extension)}).`,
      )
    }
    if (isTriadSkeletonId(this.#skeletonId)) {
      throw new ChordError(
        `ext(${extension}) requires a 6th or 7th skeleton (got "${this.#skeletonId}"); use set() for triad add-chords.`,
      )
    }

    const isSus2 =
      this.#skeletonId === "dom7sus2" || this.#skeletonId === "maj7sus2"
    const isSus4 =
      this.#skeletonId === "dom7sus4" || this.#skeletonId === "maj7sus4"

    const nextPanel: I_ChordIntervalPanel = { ...this.intervalPanel }
    if (extension >= 9 && !isSus2 && isNil(nextPanel[9])) {
      nextPanel[9] = "maj"
    }
    if (extension >= 11 && !isSus2 && !isSus4 && isNil(nextPanel[11])) {
      nextPanel[11] = "p"
    }
    if (extension === 13 && isNil(nextPanel[13])) {
      nextPanel[13] = "maj"
    }

    this.#applyEffectivePanel(nextPanel, this.#skeletonId)
    return this
  }

  public setSus(susNum: 2 | 4 = 2): this {
    if (susNum !== 2 && susNum !== 4) {
      throw new ChordError(
        `setSus() only accepts 2 or 4 (got ${String(susNum)}).`,
      )
    }
    const nextPanel: I_ChordIntervalPanel = { ...this.intervalPanel }
    nextPanel[3] = void 0
    if (susNum === 2) {
      if (isNotNil(SKELETON_DEGREE_MAP[this.#skeletonId][4])) {
        nextPanel[4] = void 0
      }
      nextPanel[2] = "maj"
    } else {
      if (isNotNil(SKELETON_DEGREE_MAP[this.#skeletonId][2])) {
        nextPanel[2] = void 0
      }
      nextPanel[4] = "p"
    }
    this.#applyEffectivePanel(nextPanel, susNum === 2 ? "sus2" : "sus4")
    return this
  }

  public setOmit(...degrees: T_ChordIntervalNum[]): this {
    if (degrees.length === 0) {
      throw new ChordError("setOmit() requires at least one degree.")
    }
    const nextPanel: I_ChordIntervalPanel = { ...this.intervalPanel }
    for (const d of degrees) {
      if (!VALID_DEGREE_SET.has(d)) {
        throw new ChordError(`Cannot omit unsupported degree: ${String(d)}.`)
      }
      nextPanel[d] = void 0
    }
    this.#applyEffectivePanel(nextPanel, this.#skeletonId)
    return this
  }

  public unset(...degrees: T_ChordIntervalNum[]): this {
    if (degrees.length === 0) {
      throw new ChordError("unset() requires at least one degree.")
    }
    const baseMap = SKELETON_DEGREE_MAP[this.#skeletonId]
    const nextPanel: I_ChordIntervalPanel = { ...this.intervalPanel }
    for (const d of degrees) {
      if (!VALID_DEGREE_SET.has(d)) {
        throw new ChordError(`Cannot unset unsupported degree: ${String(d)}.`)
      }
      nextPanel[d] = baseMap[d]
    }
    this.#applyEffectivePanel(nextPanel, this.#skeletonId)
    return this
  }

  public clearDecorations(): this {
    this.#decorations = { ...EMPTY_TRANSFORM_PANEL }
    return this
  }

  public clearTransform(): this {
    return this.clearDecorations()
  }

  public toSkeleton(): Chord {
    return new Chord(this.rootPianoKeyId, this.#skeletonId)
  }

  public toTriadSkeleton(): Chord {
    return new Chord(this.rootPianoKeyId, this.triadSkeletonId)
  }

  // ==================== 第二层：客观琴键与音程面板 ====================

  public get intervalPanel(): I_ChordIntervalPanel {
    return cls_getIntervalPanel(this.#skeletonId, this.#decorations)
  }

  public get intervalList(): [T_IntervalType, number][] {
    const result: [T_IntervalType, number][] = []
    const panel = this.intervalPanel
    for (const deg of CHORD_DEGREES) {
      const itv = panel[deg]
      if (isNotNil(itv)) {
        result.push([itv, deg])
      }
    }
    return result
  }

  public get pianoKeyIds(): number[] {
    const result: number[] = [this.rootPianoKeyId]
    const panel = this.intervalPanel
    for (const deg of CHORD_DEGREES) {
      const itv = panel[deg]
      if (isNotNil(itv)) {
        const interval = new Interval(itv, deg)
        result.push((this.rootPianoKeyId + interval.semitoneGap) % 12)
      }
    }
    return uniq(result)
  }

  public get pianoKeyIdsSorted(): number[] {
    return [...this.pianoKeyIds].sort((a, b) => a - b)
  }

  public get notesNum(): number {
    return this.pianoKeyIds.length
  }

  /** 12-bit 键位掩码 keyMaskFromIds(pianoKeyIds) */
  public get keyMask(): number {
    return keyMaskFromIds(this.pianoKeyIds)
  }

  /** 有效度数（含根音 1 及 2..13）→ 琴键 0–11 */
  public get degreeToPianoKeyId(): Partial<Record<1 | T_ChordIntervalNum, number>> {
    const result: Partial<Record<1 | T_ChordIntervalNum, number>> = {
      1: this.rootPianoKeyId,
    }
    const panel = this.intervalPanel
    for (const deg of CHORD_DEGREES) {
      const itv = panel[deg]
      if (isNotNil(itv)) {
        const interval = new Interval(itv, deg)
        result[deg] = (this.rootPianoKeyId + interval.semitoneGap) % 12
      }
    }
    return result
  }

  /** 以当前 rootPianoKeyId 为最低音向上单调递增合成 MIDI 并反查和弦 */
  public find(config?: I_FindChordConfig): I_FindResult[] {
    return cls_findChord(this, config)
  }

  // ==================== 第三层：五线谱音名拼写（ChordSpelling） ====================

  /**
   * 枚举当前 rootPianoKeyId 下 17 个标准 isNormal 候选根音拼写，
   * 剔除 |alter| >= 3 方案并按最简谱面序排列。
   */
  public getSpellings(): readonly I_ChordSpelling[] {
    return computeChordSpellings(this.rootPianoKeyId, this.intervalList)
  }

  /** 返回最简首选五线谱和弦拼写（平手时按 prefer 决胜，默认 "flat"） */
  public getPreferredSpelling(prefer?: "flat" | "sharp"): I_ChordSpelling {
    return selectPreferredChordSpelling(
      this.rootPianoKeyId,
      this.getSpellings(),
      defaultTo(prefer, "flat"),
    )
  }

  /**
   * 按指定根音音名 (step, alter?) 获取第三层和弦拼写（接受全部 35 个 |rootAlter| <= 2 根音）；
   * 键位不符或触发 |alter| >= 3 时显式抛 ChordError 并附同键合法等音建议。
   */
  public getSpelling(
    step: T_NoteStep,
    alter?: T_AlterValue,
  ): I_ChordSpelling {
    return computeChordSpellingForRoot(
      this.rootPianoKeyId,
      this.intervalList,
      this.getSpellings(),
      step,
      alter,
    )
  }
}

export default Chord
