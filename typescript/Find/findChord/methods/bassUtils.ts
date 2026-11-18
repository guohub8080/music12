/**
 * bass 便利层(P4,纯函数——输出层工具,禁止揉进身份层)
 *
 * 设计依据(用户裁决,spec/10 P4 / spec/06 §1.5):
 * - v4 返回数组、转位由消费端按需计算是**故意设计**(库不代替消费端猜测);
 * - 本文件只把 mtkit v3 时代应用层的「最低音 %12 对比读法根音」手法沉淀为
 *   三个纯函数,方便消费端;不修改 findChord 结果结构,不新增身份层字段。
 *
 * 符号体系:PianoKey.SYMBOLS 单字母(C P D Q E F X G Y A Z B),
 * 与结果里的 pianoKeySymbolRoot 同源;要传统音名(C#/Db 双拼写)走 Note 层。
 */
import { isString, isNotNil } from "es-toolkit/predicate"
import { isArray, min, defaultTo } from "es-toolkit/compat"
import { PianoKey } from "@pianokey"

/**
 * 读法入参的结构最小面(findChord 结果天然满足;避免与 index 循环引用)
 */
export type I_BassReadingInput = {
  /** 读法根音 pianoKeyId */
  pianoKeyIdRoot: number
  /** 根音符号(单字母体系) */
  pianoKeySymbolRoot: string
  /** true=chord 公式条目 / false=special-set 条目 */
  isChordFormula: boolean
  /** 记谱原子:chord 条目为字符串;set 条目为分组对象 */
  scoreDisplay: string | Record<string, number | number[]>
  /** 完整和弦名(chord=根音+公式id;set=根音·中文名) */
  chordName: string
}

/**
 * 取实际最低音的 pianoKeyId(= bass)
 *
 * 只看音高类,与八度无关;[64,67,72] 的 bass 是 E(pianoKeyId 4)。
 * 纯输出工具:单音也有 bass,不做 ≥3 音和弦校验(那是 findChord 的契约)。
 *
 * @example
 * getBassPianoKeyId([64, 67, 72])  // → 4(E)
 * getBassPianoKeyId([60, 64, 67])  // → 0(C)
 */
export const getBassPianoKeyId = (midiPitchList: number[]): number => {
  if (!isArray(midiPitchList) || midiPitchList.length === 0) {
    throw new Error("Input must be a non-empty array.")
  }
  // length ≥ 1 已校验,min 不会返回 undefined
  return (min(midiPitchList) as number) % 12
}

/**
 * 判断某条读法相对实际发音列表是否转位
 *
 * bass 音高类 !== 读法根音音高类 → 转位。与 isRootPosition 正交:
 * 后者只回声「是否指定了 rootNoteLocation」,不做实际检测(故意的退化语义)。
 *
 * @example
 * isInversion(readingOfC, [64, 67, 72])  // → true(E 是 C 三和弦的低音)
 * isInversion(readingOfC, [60, 64, 67])  // → false
 */
export const isInversion = (reading: I_BassReadingInput, midiPitchList: number[]): boolean =>
  getBassPianoKeyId(midiPitchList) !== reading.pianoKeyIdRoot

/**
 * slash 记谱组合器:转位时给读法拼「根音/低音」尾巴
 *
 * 显示基底默认取:chord 条目 = 根音符号 + scoreDisplay 字符串;
 * set 条目(scoreDisplay 是分组对象)= chordName。要含变换记号的完整符号,
 * 自行传 base(如 reading.chord?.scoreSymbol)——组合器不代替消费端选层。
 * 根音位(非转位)原样返回基底,不加尾巴。
 *
 * @example
 * slashDisplay(readingOfC, [64, 67, 72])     // → "C/E"(maj3 的 scoreDisplay 为空串)
 * slashDisplay(readingOfCdom7, [64, 67, 72, 76])  // → "C7/E"
 * slashDisplay(readingOfC, [60, 64, 67])     // → "C"(根音位,原样返回基底)
 */
export const slashDisplay = (
  reading: I_BassReadingInput,
  midiPitchList: number[],
  base?: string
): string => {
  const fallback = isString(reading.scoreDisplay) && reading.isChordFormula
    ? reading.pianoKeySymbolRoot + reading.scoreDisplay
    : reading.chordName
  const displayBase = defaultTo(base, fallback)
  if (!isInversion(reading, midiPitchList)) {
    return displayBase
  }
  const bassSymbol = PianoKey.SYMBOLS[getBassPianoKeyId(midiPitchList)]
  return isNotNil(bassSymbol) ? displayBase + "/" + bassSymbol : displayBase
}
