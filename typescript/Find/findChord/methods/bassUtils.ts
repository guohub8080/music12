import { defaultTo, isArray, min } from "es-toolkit/compat"
import { isNotNil, isString } from "es-toolkit/predicate"
import { PianoKey } from "@pianokey"

/**
 * 读法入参的结构最小面（findChord / findByHash 结果天然满足）
 */
export type I_BassReadingInput = {
  /** 读法根音 pianoKeyId (0–11) */
  rootPianoKeyId: number
  /** 根音单字母位置符号 */
  rootPianoKeySymbol: string
  /** true=chord 公式条目 / false=special-set 条目 */
  isChordFormula: boolean
  /** 记谱原子：chord 条目为字符串；set 条目为分组对象 */
  scoreDisplay: string | Record<string, number | number[]>
  /** 完整和弦名（chord=根音+公式id；set=根音·中文名） */
  chordName: string
}

/**
 * 取实际最低音的非负正模 pianoKeyId（单音也合法，不设 3 音门槛，spec/06 §1.4）
 */
export const getBassPianoKeyId = (midiPitchList: number[]): number => {
  if (!isArray(midiPitchList) || midiPitchList.length === 0) {
    throw new Error("Input must be a non-empty array.")
  }
  const minMidi = min(midiPitchList) as number
  return ((minMidi % 12) + 12) % 12
}

/**
 * 判断某条读法相对实际发音列表是否转位（bass !== rootPianoKeyId）
 */
export const isInversion = (
  reading: I_BassReadingInput,
  midiPitchList: number[],
): boolean => getBassPianoKeyId(midiPitchList) !== reading.rootPianoKeyId

/**
 * slash 记谱组合器：转位时给读法拼「根音/低音」尾巴
 */
export const slashDisplay = (
  reading: I_BassReadingInput,
  midiPitchList: number[],
  base?: string,
): string => {
  const fallback =
    isString(reading.scoreDisplay) && reading.isChordFormula
      ? reading.rootPianoKeySymbol + reading.scoreDisplay
      : reading.chordName
  const displayBase = defaultTo(base, fallback)
  if (!isInversion(reading, midiPitchList)) {
    return displayBase
  }
  const bassSymbol = PianoKey.SYMBOLS[getBassPianoKeyId(midiPitchList)]
  return isNotNil(bassSymbol) ? `${displayBase}/${bassSymbol}` : displayBase
}
