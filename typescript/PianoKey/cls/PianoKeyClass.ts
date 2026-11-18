import { defaultTo } from 'es-toolkit/compat';
import { isNil } from 'es-toolkit/predicate';
import NOTE_META from "@note/static/NOTE_META"
import { T_NoteStep, T_AlterValue } from "@common/static/NOTE_TYPES"
import type { Note } from "@note/cls/NoteClass"
import cls_getNotes from "./classFn/cls_getNotes"

/**
 * 钢琴键类
 *
 * 表示钢琴上的一个键，基于 pianoKeyId（0-11）和 octave。
 *
 * ### 键盘布局（一个八度内）
 *
 * pianoKeyId: 0   1   2   3   4   5   6   7   8   9  10  11
 * 音名:      C   C#  D   D#  E   F   F#  G   G#  A   A#  B
 * 键类型:    白  黑  白  黑  白  白  黑  白  黑  白  黑  白
 *
 * @example
 * const c4 = new PianoKey(0)       // C4（默认八度4）
 * const cSharp4 = new PianoKey(1)  // C#4
 * const g5 = new PianoKey(7, 5)    // G5
 *
 * // 从音符创建
 * const fromCSharp = PianoKey.fromNote('C', 1)     // C#4
 * const fromEFlat5 = PianoKey.fromNote('E', -1, 5) // Eb5
 *
 * // 获取等音异名
 * c4.getNotes()  // [C4]
 * cSharp4.getNotes()  // [C#4, Db4]
 */
export class PianoKey {
  /**
   * 钢琴键位置符号（纯位置助记，不带乐理含义）
   *
   * 白键用 CDEFGAB（与音名一致），黑键用 PQXYZ（不与音名冲突）：
   * pianoKeyId: 0  1  2  3  4  5  6  7  8  9  10  11
   * symbol:     C  P  D  Q  E  F  X  G  Y  A  Z   B
   */
  static readonly SYMBOLS = ["C","P","D","Q","E","F","X","G","Y","A","Z","B"] as const

  /** 钢琴键位置（0-11） */
  public pianoKeyId: number
  /** 八度数 */
  public octave: number
  /** 是否为黑键 */
  public get isBlack(): boolean {
    return defaultTo(NOTE_META.find(x => x.pianoKeyId === this.pianoKeyId)?.isBlack, false)
  }
  /** 位置符号（C/P/D/Q/E/F/X/G/Y/A/Z/B） */
  public get symbol(): string {
    return PianoKey.SYMBOLS[this.pianoKeyId]
  }

  constructor(pianoKeyId: number, octave: number = 4) {
    if (pianoKeyId < 0 || pianoKeyId > 11) {
      throw new Error("pianoKeyId must be between 0 and 11.")
    }
    this.pianoKeyId = pianoKeyId
    this.octave = octave
  }

  /** MIDI 音高值 */
  public get pitchValue(): number {
    return this.octave * 12 + this.pianoKeyId
  }

  /**
   * 从音符信息创建 PianoKey 实例
   * @param step 音名（C, D, E, F, G, A, B）
   * @param alter 变化音（-2 到 2）
   * @param octave 八度数，默认 4
   * @returns PianoKey 实例
   */
  static fromNote(step: T_NoteStep, alter: T_AlterValue, octave: number = 4): PianoKey {
    const noteMeta = NOTE_META.find(x => x.step === step && x.alter === alter)
    if (isNil(noteMeta)) {
      throw new Error(`Invalid note: ${step} with alter ${alter}`)
    }
    return new PianoKey(noteMeta.pianoKeyId, octave)
  }

  /**
   * 从位置符号创建 PianoKey 实例
   * @param symbolArray [八度, 符号]，符号为 C/P/D/Q/E/F/X/G/Y/A/Z/B
   * @returns PianoKey 实例
   *
   * @example
   * PianoKey.fromSymbol([4, "P"])  // pianoKeyId=1, octave=4（C#4）
   * PianoKey.fromSymbol([5, "X"])  // pianoKeyId=6, octave=5（F#5）
   * PianoKey.fromSymbol([3, "B"])  // pianoKeyId=11, octave=3（B3）
   */
  static fromSymbol(symbolArray: [number, string]): PianoKey {
    const [octave, symbol] = symbolArray
    const pianoKeyId = (PianoKey.SYMBOLS as readonly string[]).indexOf(symbol)
    if (pianoKeyId === -1) {
      throw new Error(`Invalid symbol: ${symbol}. Must be one of C/P/D/Q/E/F/X/G/Y/A/Z/B.`)
    }
    return new PianoKey(pianoKeyId, octave)
  }

  /**
   * 从 MIDI 音高值创建 PianoKey 实例
   * @param pitchInt MIDI 音高值（octave = floor(pitchInt / 12)，故 60 = C5、48 = C4）
   * @returns PianoKey 实例
   */
  static fromPitchInt(pitchInt: number): PianoKey {
    const octave = Math.floor(pitchInt / 12)
    const pianoKeyId = ((pitchInt % 12) + 12) % 12
    return new PianoKey(pianoKeyId, octave)
  }

  /**
   * 获取该位置的所有音符（等音异名）
   * @param config 配置选项
   * @param config.isNormal 是否只获取常用音符，默认 false（返回全部等音拼写，含重升降）
   * @param config.alterAbsLte 变化音绝对值上限（0, 1, 2）
   * @returns 音符数组
   *
   * @example
   * const c4 = new PianoKey(0)  // C4
   * c4.getNotes()  // [C4, B♯3, D♭♭4]（默认返回全部等音拼写）
   * c4.getNotes({ isNormal: true })  // [C4]
   *
   * const cSharp4 = new PianoKey(1)  // C#4
   * cSharp4.getNotes()  // [C♯4, D♭4, B♯♯3]
   * cSharp4.getNotes({ isNormal: true })  // [C♯4, D♭4]
   */
  public getNotes(config?: { isNormal?: boolean, alterAbsLte?: 0 | 1 | 2 }): InstanceType<typeof Note>[] {
    return cls_getNotes(this, config)
  }

  /**
   * 移动指定半音数，返回新的 PianoKey 实例
   * @param num 移动的半音数（正数向上，负数向下）
   * @returns 新的 PianoKey 实例
   *
   * @example
   * const c4 = new PianoKey(0, 4)  // C4
   * c4.add(2)  // PianoKey(2, 4) = D4
   * c4.add(12) // PianoKey(0, 5) = C5
   */
  public add(num: number): PianoKey {
    const newPitchValue = this.pitchValue + num
    const newOctave = Math.floor(newPitchValue / 12)
    const newPianoKeyId = ((newPitchValue % 12) + 12) % 12  // 处理负数
    return new PianoKey(newPianoKeyId, newOctave)
  }
}
