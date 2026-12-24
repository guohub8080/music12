import { isNil, isNotNil } from "es-toolkit/predicate"
import { some, uniq } from "es-toolkit/compat"
import { Note } from "@note/cls/NoteClass"
import { getNoteByPianoKeyId } from "@note"
import { ChordError } from "@common/processError/errorTypes"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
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
import { cls_initChord } from "./classFn/cls_initChord"
import { parseChordDegreeInput } from "./classFn/cls_setChordDegree"
import { cls_getIntervalPanel } from "./classFn/cls_getIntervalPanel"
import { cls_getScoreSymbol } from "./classFn/cls_getScoreSymbol"
import { cls_getNotesList } from "./classFn/cls_getNotesList"
import { cls_findChord } from "./classFn/cls_findChord"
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
 * Chord —— v6.0 18 原子骨架 + 装饰面板双射模型
 *
 * 内核状态：
 *   rootPianoKeyId (0..11)
 * + skeletonId (T_SkeletonId：18 个原子功能骨架之一)
 * + decorations (I_TransformPanel：相对 skeletonId 的规范装饰/变音/省略面板)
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
    return some(this.#decorations, (v) => isNotNil(v))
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

  /**
   * 变长单点度数写入/变音（顺序无关，支持如 .set("b5")、.set("#5", "b9")）
   */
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

  /**
   * 三度高叠 9 / 11 / 13 套餐（仅限 12 个六度/七度四音骨架）
   */
  public ext(extension: 9 | 11 | 13): this {
    if (extension !== 9 && extension !== 11 && extension !== 13) {
      throw new ChordError(`ext() only accepts 9, 11, or 13 (got ${String(extension)}).`)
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

  /**
   * 挂留切换（2 或 4）
   */
  public setSus(susNum: 2 | 4 = 2): this {
    if (susNum !== 2 && susNum !== 4) {
      throw new ChordError(`setSus() only accepts 2 or 4 (got ${String(susNum)}).`)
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

  /**
   * 省略一个或多个度数
   */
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

  /**
   * 卸载指定度数的装饰或取消该度数的 omit，恢复当前骨架在该度数的默认状态
   */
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

  /** 原地清空全部装饰，回到当前 skeletonId 纯骨架 */
  public clearDecorations(): this {
    this.#decorations = { ...EMPTY_TRANSFORM_PANEL }
    return this
  }

  /** 兼容别名：原地清空全部装饰 */
  public clearTransform(): this {
    return this.clearDecorations()
  }

  /** 第一阶纯剥离：返回剥掉全部装饰后的 18 功能骨架新实例（如 Cmaj7#11→Cmaj7，C69→C6，C(b5)→C） */
  public toSkeleton(): Chord {
    return new Chord(this.rootPianoKeyId, this.#skeletonId)
  }

  /** 第二阶纯剥离：返回退回 6 三音/挂留根基的新实例（如 Cmaj7#11→C，C69→C，C6→C，Cø→C°） */
  public toTriadSkeleton(): Chord {
    return new Chord(this.rootPianoKeyId, this.triadSkeletonId)
  }

  // ==================== 音程与音高计算属性 ====================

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

  // ==================== 音符与反查 ====================

  public getRootNotes(octave: number = 4): InstanceType<typeof Note>[] {
    return getNoteByPianoKeyId(this.rootPianoKeyId, { octave })
  }

  public getNotesList(octave: number = 4): InstanceType<typeof Note>[] {
    return cls_getNotesList(this.pianoKeyIds, octave)
  }

  public get simpleDescription(): string {
    return this.getNotesList()
      .map((n) => n.simpleDescription)
      .join(",")
  }

  public find(config?: { isStrict?: boolean }) {
    return cls_findChord(this, config)
  }
}

export default Chord
