import pcsetFormulasJson from "@static-data/pcset-formulas.json"
import { defaultTo, values } from "es-toolkit/compat"
import { isNumber } from "es-toolkit/predicate"
import {
  idsFromKeyMask,
  keyMaskFromIds,
  maskDistance,
  primeFormMask,
  rotate,
} from "@common/keyMask"
import { PianoKey } from "@pianokey"
import { CHORD_FORMULA_META_MAP } from "@chord-formula/static/chord-formula-data"

export type I_PcsetResult = {
  type: "pcset"
  /** 降级层标识：永远排在和弦结果之后 */
  level: 3
  /** prime form 的音（移调+反转等价类的最紧凑代表） */
  primeFormIds: number[]
  forte?: string
  cnName?: string
  name?: string
  description?: string
  pianoKeyIdsSorted: number[]
  isRootPosition: false
  nearestDistance: number
  nearests?: Array<{
    chordFormulaId: string
    root: number
    transformString: string
    maskDistance: number
  }>
}

interface I_ChordMaskEntry {
  chordFormulaId: string
  rootPianoKeyId: number
  keyMask: number
  pianoKeyIdsSorted: number[]
  pianoKeyIdToDegree: Record<number, number>
}

const NAME_TABLE = pcsetFormulasJson as Record<
  string,
  {
    forte: string
    cnName: string
    name: string
    description: string
    tags: string[]
  }
>

/**
 * 模块初始化期直接由 97 条 chord-formulas 的 baseKeyMask 位旋转 12 根音构建轻量内存池（零实例大表依赖）
 */
const CHORD_MASK_POOL: readonly I_ChordMaskEntry[] = (() => {
  const pool: I_ChordMaskEntry[] = []
  for (const meta of values(CHORD_FORMULA_META_MAP)) {
    for (let root = 0; root < 12; root++) {
      const keyMask = rotate(meta.baseKeyMask, root)
      const pianoKeyIdsSorted = idsFromKeyMask(keyMask)
      const pianoKeyIdToDegree: Record<number, number> = { [root]: 1 }
      for (let i = 0; i < meta.intervalList.length; i++) {
        const deg = meta.intervalList[i][1]
        const semi = meta.semitonesList[i]
        const pk = (root + semi) % 12
        pianoKeyIdToDegree[pk] = deg
      }
      pool.push({
        chordFormulaId: meta.chordFormulaId,
        rootPianoKeyId: root,
        keyMask,
        pianoKeyIdsSorted,
        pianoKeyIdToDegree,
      })
    }
  }
  return pool
})()

/**
 * 识别音集的 prime form 身份与最近邻标准和弦
 */
export const findPcset = (sortedIds: number[]): I_PcsetResult => {
  const pfMask = primeFormMask(sortedIds)
  const primeFormIds = idsFromKeyMask(pfMask)
  const named = NAME_TABLE[primeFormIds.join(",")]

  const inputMask = keyMaskFromIds(sortedIds)
  const SYMBOLS = PianoKey.SYMBOLS

  const describe = (inst: I_ChordMaskEntry, d: number) => {
    const omittedDegrees = inst.pianoKeyIdsSorted
      .filter(k => !sortedIds.includes(k))
      .map(k => inst.pianoKeyIdToDegree[k])
      .filter(isNumber)
    const needsRoot = omittedDegrees.includes(1)
    const omitDegrees = omittedDegrees.filter(deg => deg !== 1)
    const extra = sortedIds
      .filter(k => !inst.pianoKeyIdsSorted.includes(k))
      .map(k => SYMBOLS[k])
    const parts: string[] = []
    if (needsRoot) parts.push("needRoot")
    if (omitDegrees.length) parts.push(`omit${omitDegrees.join(",")}`)
    if (extra.length) parts.push(`extra${extra.join(",")}`)
    return {
      chordFormulaId: inst.chordFormulaId,
      root: inst.rootPianoKeyId,
      transformString: parts.length > 0 ? parts.join(" ") : "(完全一致)",
      maskDistance: d,
    }
  }

  let bestDist = Infinity
  let nearests: I_PcsetResult["nearests"] = []
  for (const inst of CHORD_MASK_POOL) {
    const d = maskDistance(inputMask, inst.keyMask)
    if (d < bestDist) {
      bestDist = d
      nearests = [describe(inst, d)]
    } else if (d === bestDist) {
      nearests.push(describe(inst, d))
    }
  }

  return {
    type: "pcset",
    level: 3,
    primeFormIds,
    ...defaultTo(named, {}),
    pianoKeyIdsSorted: sortedIds,
    isRootPosition: false,
    nearestDistance: bestDist,
    nearests: bestDist <= 4 ? nearests : void 0,
  }
}

export default findPcset
