import { defaultTo, isArray, keys, uniq } from "es-toolkit/compat"
import { isBoolean, isNil, isNotNil, isNumber, isString } from "es-toolkit/predicate"
import { CHORD_FORMULA_META_MAP } from "@chord-formula/static/chord-formula-data"
import {
  SKELETON_IDS,
  TRIAD_SKELETON_IDS,
  type T_SkeletonId,
} from "@chord-formula/static/deriveSkeleton"
import { ChordError } from "@common/processError/errorTypes"

export type T_ChromaPreset =
  | "triad"
  | "pop14"
  | "skeleton18"
  | "standard51"
  | "all97"

export interface I_ChromaScoreConfig {
  /** 可选低音通道 12 维非负权重（用于区分转位与根音归属） */
  bassChroma?: readonly number[]
  /** 返回前 K 条候选（正整数，默认 5） */
  topK?: number
  /** 词表预设（与 formulaIds 互斥，formulaIds 优先；默认 "standard51"） */
  preset?: T_ChromaPreset
  /** 显式指定候选公式 id 列表（覆盖 preset） */
  formulaIds?: readonly string[]
  /** 按 deriveTags 过滤候选公式（AND 语义，与 preset/formulaIds 取交集） */
  tags?: readonly string[]
  /** 是否纳入 2 音强力和弦 power5 ([0, 7]) 模板（默认 true） */
  includePowerChord?: boolean
  /** 多余音惩罚系数 α（默认 0.50） */
  extraTonePenalty?: number
  /** 缺音惩罚系数 β（默认 0.35） */
  missingTonePenalty?: number
  /** 根音在主 chroma 的加权偏置 γ_root（默认 0.15） */
  rootBias?: number
  /** 低音在 bassChroma 命中根音的加权偏置 γ_bass（默认 0.25） */
  bassWeight?: number
  /** 超过 3 音后的每增一音复杂度先验惩罚 λ_comp（默认 0.04，防大公式吞并三和弦） */
  complexityPenalty?: number
}

export interface I_ChromaChordCandidate {
  rootPianoKeyId: number
  skeletonId: T_SkeletonId | null
  formulaId: string
  score: number
  matchedEnergy: number
  extraEnergy: number
  coverage: number
  notesNum: number
  bassPianoKeyId: number | null
}

export interface I_WeightedMidiNote {
  midi: number
  /** 权重（如力度×时值），缺省 1.0，必须有限且 > 0 */
  weight?: number
}

interface I_ChromaTemplate {
  formulaId: string
  skeletonId: T_SkeletonId | null
  offsets: readonly number[]
  notesNum: number
  tags: readonly string[]
}

const POP14_IDS: readonly string[] = [
  ...TRIAD_SKELETON_IDS,
  "maj7",
  "dom7",
  "min7",
  "dim7",
  "halfdim7",
  "maj6",
  "min6",
  "maj3add9",
]

const STANDARD51_IDS: readonly string[] = [
  ...POP14_IDS,
  "minmaj7",
  "maj7#5",
  "maj3b5",
  "maj3add11",
  "min3add9",
  "min3add11",
  "maj6add9",
  "min6add9",
  "maj3add2",
  "min3add2",
  "maj3add#11",
  "min3add#11",
  "sus2add6",
  "sus4add6",
  "dom7sus2",
  "dom7sus4",
  "maj7sus2",
  "maj7sus4",
  "dom9sus4",
  "dom13sus4",
  "maj9",
  "dom9",
  "min9",
  "maj11",
  "dom11",
  "min11",
  "maj13",
  "dom13",
  "min13",
  "dom7#5",
  "dom7b5",
  "dom7b9",
  "dom7#9",
  "dom7#11",
  "dom7b13",
  "maj7#11",
  "min7b9",
]

const ALL97_IDS: readonly string[] = keys(CHORD_FORMULA_META_MAP)

const PRESET_FORMULA_IDS: Record<T_ChromaPreset, readonly string[]> = {
  triad: TRIAD_SKELETON_IDS,
  pop14: POP14_IDS,
  skeleton18: SKELETON_IDS,
  standard51: STANDARD51_IDS,
  all97: ALL97_IDS,
}

const TEMPLATE_CACHE: Record<string, I_ChromaTemplate> = (() => {
  const map: Record<string, I_ChromaTemplate> = {
    power5: {
      formulaId: "power5",
      skeletonId: null,
      offsets: [0, 7],
      notesNum: 2,
      tags: [],
    },
  }
  for (const id of ALL97_IDS) {
    const meta = CHORD_FORMULA_META_MAP[id]
    const offsets = uniq([
      0,
      ...meta.semitonesList.map((s) => ((s % 12) + 12) % 12),
    ])
    map[id] = {
      formulaId: meta.chordFormulaId,
      skeletonId: meta.skeletonId,
      offsets,
      notesNum: offsets.length,
      tags: meta.tags,
    }
  }
  return map
})()

const TIE_EPSILON = 1e-9

const validateChromaVector = (
  vec: readonly number[],
  name: string,
): number => {
  if (!isArray(vec) || vec.length !== 12) {
    throw new ChordError(`${name} must have length 12.`)
  }
  let sum = 0
  for (let i = 0; i < 12; i++) {
    const v = vec[i]
    if (!isNumber(v) || !Number.isFinite(v) || v < 0) {
      throw new ChordError(`${name} values must be finite and non-negative.`)
    }
    sum += v
  }
  return sum
}

const validateNonNegativeFinite = (val: number, name: string): void => {
  if (!isNumber(val) || !Number.isFinite(val) || val < 0) {
    throw new RangeError(`${name} must be finite and non-negative.`)
  }
}

const resolveCandidateTemplates = (
  config?: I_ChromaScoreConfig,
): I_ChromaTemplate[] => {
  const includePower = isBoolean(config?.includePowerChord)
    ? config.includePowerChord
    : true

  let selectedIds: string[]
  if (isNotNil(config?.formulaIds)) {
    if (!isArray(config.formulaIds)) {
      throw new ChordError("formulaIds must be an array of formula IDs.")
    }
    for (const id of config.formulaIds) {
      if (!isString(id) || isNil(TEMPLATE_CACHE[id])) {
        throw new ChordError(`Unknown chord formulaId in scoreChroma: "${String(id)}".`)
      }
    }
    selectedIds = uniq([...config.formulaIds]).filter(
      (id) => includePower || id !== "power5",
    )
  } else {
    const preset: T_ChromaPreset = defaultTo(config?.preset, "standard51")
    const presetList = PRESET_FORMULA_IDS[preset]
    if (isNil(presetList)) {
      throw new ChordError(`Unknown chroma preset: "${String(preset)}".`)
    }
    selectedIds = [...presetList]
    if (includePower) {
      selectedIds.push("power5")
    }
  }

  let templates = selectedIds.map((id) => TEMPLATE_CACHE[id])

  if (isNotNil(config?.tags) && config.tags.length > 0) {
    const requiredTags = config.tags
    templates = templates.filter((tpl) =>
      requiredTags.every((tag) => tpl.tags.includes(tag)),
    )
  }

  return templates
}

/**
 * 12 维连续 Chroma 向量模板打分引擎（spec/06 §10.1–§10.3）
 */
export const scoreChroma = (
  chroma: readonly number[],
  config?: I_ChromaScoreConfig,
): I_ChromaChordCandidate[] => {
  const chromaSum = validateChromaVector(chroma, "chroma")

  let bassSum = 0
  if (isNotNil(config?.bassChroma)) {
    bassSum = validateChromaVector(config.bassChroma, "bassChroma")
  }

  const topK = defaultTo(config?.topK, 5)
  if (!isNumber(topK) || !Number.isInteger(topK) || topK < 1) {
    throw new RangeError("topK must be a positive integer.")
  }

  const alpha = defaultTo(config?.extraTonePenalty, 0.5)
  const beta = defaultTo(config?.missingTonePenalty, 0.35)
  const gammaRoot = defaultTo(config?.rootBias, 0.15)
  const gammaBass = defaultTo(config?.bassWeight, 0.25)
  const lambdaComp = defaultTo(config?.complexityPenalty, 0.04)

  validateNonNegativeFinite(alpha, "extraTonePenalty")
  validateNonNegativeFinite(beta, "missingTonePenalty")
  validateNonNegativeFinite(gammaRoot, "rootBias")
  validateNonNegativeFinite(gammaBass, "bassWeight")
  validateNonNegativeFinite(lambdaComp, "complexityPenalty")

  const templates = resolveCandidateTemplates(config)

  if (chromaSum === 0 || templates.length === 0) {
    return []
  }

  const cNorm = new Array<number>(12)
  for (let i = 0; i < 12; i++) {
    cNorm[i] = chroma[i] / chromaSum
  }

  const bNorm = new Array<number>(12).fill(0)
  let bassPianoKeyId: number | null = null
  if (isNotNil(config?.bassChroma) && bassSum > 0) {
    let bestIdx = 0
    let bestVal = -1
    for (let i = 0; i < 12; i++) {
      const val = config.bassChroma[i] / bassSum
      bNorm[i] = val
      if (val > bestVal) {
        bestVal = val
        bestIdx = i
      }
    }
    bassPianoKeyId = bestIdx
  }

  const candidates: I_ChromaChordCandidate[] = []

  for (const tpl of templates) {
    const n = tpl.notesNum
    const tau = 1 / (4 * n)
    const extraTones = n > 3 ? n - 3 : 0

    for (let r = 0; r < 12; r++) {
      let matchedEnergy = 0
      let covAcc = 0

      for (let j = 0; j < n; j++) {
        const pk = (r + tpl.offsets[j]) % 12
        const ck = cNorm[pk]
        matchedEnergy += ck
        const ratio = ck / tau
        covAcc += ratio >= 1 ? 1 : ratio
      }

      const extraEnergy = Math.max(0, 1 - matchedEnergy)
      const coverage = covAcc / n
      const missRatio = 1 - coverage

      const score =
        matchedEnergy -
        alpha * extraEnergy -
        beta * missRatio +
        gammaRoot * cNorm[r] +
        gammaBass * bNorm[r] -
        lambdaComp * extraTones

      candidates.push({
        rootPianoKeyId: r,
        skeletonId: tpl.skeletonId,
        formulaId: tpl.formulaId,
        score,
        matchedEnergy,
        extraEnergy,
        coverage,
        notesNum: n,
        bassPianoKeyId,
      })
    }
  }

  candidates.sort((a, b) => {
    if (Math.abs(a.score - b.score) > TIE_EPSILON) {
      return b.score - a.score
    }
    if (Math.abs(a.matchedEnergy - b.matchedEnergy) > TIE_EPSILON) {
      return b.matchedEnergy - a.matchedEnergy
    }
    if (a.notesNum !== b.notesNum) {
      return a.notesNum - b.notesNum
    }
    if (a.rootPianoKeyId !== b.rootPianoKeyId) {
      return a.rootPianoKeyId - b.rootPianoKeyId
    }
    return a.formulaId < b.formulaId ? -1 : a.formulaId > b.formulaId ? 1 : 0
  })

  return candidates.slice(0, topK)
}

/**
 * 带权 MIDI 纵切窗口和弦识别（支持 2 音强力和弦与 8+ 音带经过音/噪声窗口，spec/06 §10.4）
 */
export const findChordWeighted = (
  notes: readonly I_WeightedMidiNote[],
  config?: I_ChromaScoreConfig,
): I_ChromaChordCandidate[] => {
  if (!isArray(notes)) {
    throw new ChordError("notes must be an array.")
  }

  for (const item of notes) {
    if (
      isNil(item) ||
      !isNumber(item.midi) ||
      !Number.isFinite(item.midi) ||
      !Number.isInteger(item.midi)
    ) {
      throw new ChordError("Each weighted note midi must be a finite integer.")
    }
    const w = defaultTo(item.weight, 1)
    if (!isNumber(w) || !Number.isFinite(w) || w <= 0) {
      throw new RangeError(
        "Each weighted note weight must be a finite positive number.",
      )
    }
  }

  if (notes.length === 0) {
    return []
  }

  const chroma = new Array<number>(12).fill(0)
  let minMidi = Infinity
  for (const item of notes) {
    const w = defaultTo(item.weight, 1)
    const pk = ((item.midi % 12) + 12) % 12
    chroma[pk] += w
    if (item.midi < minMidi) {
      minMidi = item.midi
    }
  }

  let bassChroma = config?.bassChroma
  if (isNil(bassChroma)) {
    const autoBass = new Array<number>(12).fill(0)
    for (const item of notes) {
      if (item.midi <= minMidi + 2) {
        const w = defaultTo(item.weight, 1)
        const pk = ((item.midi % 12) + 12) % 12
        autoBass[pk] += w
      }
    }
    bassChroma = autoBass
  }

  return scoreChroma(chroma, {
    ...defaultTo(config, {}),
    bassChroma,
  })
}

export default scoreChroma
