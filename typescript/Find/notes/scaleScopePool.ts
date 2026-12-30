import { isArray } from "es-toolkit/compat"
import { isNil, isNotNil, isString } from "es-toolkit/predicate"
import { rotate } from "@common/keyMask"
import {
  SCALE_MODE_META_MAP,
  SCALE_MODE_PROFILES,
  SCALE_PROFILE_MAP,
} from "@scale-mode/static/scale-mode-data"
import {
  resolveScaleModeId,
  resolveScaleProfileId,
} from "@scale-mode/methods/resolveScaleModeId"
import {
  SCALE_MODE_IDS,
  type I_ScaleModeMeta,
  type I_ScaleProfile,
  type T_ScaleDegreeNum,
  type T_ScaleModeId,
  type T_ScaleProfileId,
} from "@scale-mode/static/types"
import { PIANO_KEY_SYMBOLS, type T_PianoKeySymbol } from "./pianoKeyInput"

/**
 * 全库统一 7 档音阶冷热范围预设（spec/06 §5.1）
 */
export type T_ScaleScope =
  | "major"
  | "minor"
  | "majorMinor"
  | "diatonic"
  | "western"
  | "pentatonic"
  | "all"

const MAJOR_MODES: readonly T_ScaleModeId[] = ["NATURAL_MAJOR"]
const MINOR_MODES: readonly T_ScaleModeId[] = ["NATURAL_MINOR"]
const MAJOR_MINOR_MODES: readonly T_ScaleModeId[] = [
  "NATURAL_MAJOR",
  "NATURAL_MINOR",
]
const DIATONIC_REST_MODES: readonly T_ScaleModeId[] = [
  "DORIAN",
  "PHRYGIAN",
  "LYDIAN",
  "MIXOLYDIAN",
  "LOCRIAN",
]
const DIATONIC_MODES: readonly T_ScaleModeId[] = [
  ...MAJOR_MINOR_MODES,
  ...DIATONIC_REST_MODES,
]
const WESTERN_REST_MODES: readonly T_ScaleModeId[] = [
  "HARMONIC_MAJOR",
  "HARMONIC_MINOR",
  "MELODIC_MINOR_ASCENDING",
  "MELODIC_MAJOR_DESCENDING",
]
const WESTERN_MODES: readonly T_ScaleModeId[] = [
  ...DIATONIC_MODES,
  ...WESTERN_REST_MODES,
]
const PENTATONIC_MODES: readonly T_ScaleModeId[] = [
  "GONG",
  "SHANG",
  "JUE",
  "ZHI",
  "YU",
]

const HOT_HEAD_SET = new Set<T_ScaleModeId>([
  ...WESTERN_MODES,
  ...PENTATONIC_MODES,
])
const LONG_TAIL_MODES: readonly T_ScaleModeId[] = SCALE_MODE_IDS.filter(
  id => !HOT_HEAD_SET.has(id),
)

/**
 * 高频前置的 45 个唯一调式固定排列（spec/06 §6.3）：
 * [0..2: majorMinor] → [2..7: diatonic 其余 5] → [7..11: western 其余 4] →
 * [11..16: pentatonic 5] → [16..45: 长尾 29]
 */
export const HOT_FIRST_MODE_ORDER: readonly T_ScaleModeId[] = [
  ...MAJOR_MINOR_MODES,
  ...DIATONIC_REST_MODES,
  ...WESTERN_REST_MODES,
  ...PENTATONIC_MODES,
  ...LONG_TAIL_MODES,
]

export const SCALE_SCOPE_MODE_MAP: Record<
  T_ScaleScope,
  readonly T_ScaleModeId[]
> = {
  major: MAJOR_MODES,
  minor: MINOR_MODES,
  majorMinor: MAJOR_MINOR_MODES,
  diatonic: DIATONIC_MODES,
  western: WESTERN_MODES,
  pentatonic: PENTATONIC_MODES,
  all: HOT_FIRST_MODE_ORDER,
}

export interface I_ScalePoolEntry {
  rootPianoKeyId: number
  rootPianoKeySymbol: T_PianoKeySymbol
  scaleModeId: T_ScaleModeId
  meta: I_ScaleModeMeta
  profiles: readonly I_ScaleProfile[]
  keyMask: number
  pianoKeyIds: number[]
  pianoKeyIdsSorted: number[]
  /** 索引 d-1 (0..6) → pianoKeyId (0..11) 或 -1（缺度） */
  degreeToPianoKeyId: readonly number[]
  /** 索引 pk (0..11) → degree (1..7) 或 0（非调内） */
  pianoKeyIdToDegree: readonly number[]
  /** 索引 pk (0..11) → alter 相对自然大调半音差 */
  pianoKeyIdToAlter: readonly number[]
}

/**
 * 模块初始化期由第一层 45 个 ScaleMode 预构建的 540 条紧凑第二层位掩码池（零实例大表依赖）
 */
export const SCALE_POOL: readonly I_ScalePoolEntry[] = (() => {
  const pool: I_ScalePoolEntry[] = []
  for (const modeId of HOT_FIRST_MODE_ORDER) {
    const meta = SCALE_MODE_META_MAP[modeId]
    const profiles = SCALE_MODE_PROFILES[modeId]
    for (let root = 0; root < 12; root++) {
      const keyMask = rotate(meta.baseKeyMask, root)
      const pianoKeyIds: number[] = []
      const degreeToPianoKeyId = [-1, -1, -1, -1, -1, -1, -1]
      const pianoKeyIdToDegree = [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0]
      const pianoKeyIdToAlter = [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0]

      for (let d = 1; d <= 7; d++) {
        const semi = meta.degreeSemitones[d - 1]
        if (isNil(semi)) continue
        const pk = (root + semi) % 12
        pianoKeyIds.push(pk)
        degreeToPianoKeyId[d - 1] = pk
        pianoKeyIdToDegree[pk] = d
        const alt = meta.degreeAlterations[d - 1]
        pianoKeyIdToAlter[pk] = isNil(alt) ? 0 : alt
      }

      pool.push({
        rootPianoKeyId: root,
        rootPianoKeySymbol: PIANO_KEY_SYMBOLS[root],
        scaleModeId: modeId,
        meta,
        profiles,
        keyMask,
        pianoKeyIds,
        pianoKeyIdsSorted: [...pianoKeyIds].sort((a, b) => a - b),
        degreeToPianoKeyId,
        pianoKeyIdToDegree,
        pianoKeyIdToAlter,
      })
    }
  }
  return pool
})()

export interface I_ResolvedScaleFilter {
  allowedModes: Set<T_ScaleModeId> | null
  profileOverrideByMode: Map<T_ScaleModeId, T_ScaleProfileId>
  /** 若可走连续前缀/区间切片（零拷贝快速路径），给出 [start, end) */
  contiguousSlice: readonly [number, number] | null
}

/**
 * 解析 scope / scaleModeIds 过滤条件；非法 scope 或未知 mode/profileId 均抛 RangeError
 */
export const resolveScaleFilter = (
  options:
    | {
        scope?: T_ScaleScope | readonly T_ScaleScope[]
        scaleModeIds?: readonly string[]
      }
    | undefined,
  defaultScope: T_ScaleScope,
): I_ResolvedScaleFilter => {
  const profileOverrideByMode = new Map<T_ScaleModeId, T_ScaleProfileId>()

  if (isNotNil(options?.scaleModeIds)) {
    if (!isArray(options.scaleModeIds)) {
      throw new RangeError("scaleModeIds must be an array of scale mode or profile IDs.")
    }
    const allowedModes = new Set<T_ScaleModeId>()
    for (const rawId of options.scaleModeIds) {
      if (!isString(rawId)) {
        throw new RangeError(`Invalid scaleModeId: "${String(rawId)}".`)
      }
      let canonical: T_ScaleModeId
      let activeProfile: T_ScaleProfileId
      try {
        canonical = resolveScaleModeId(rawId)
        activeProfile = resolveScaleProfileId(rawId)
      } catch {
        throw new RangeError(`Unknown scaleModeId or profileId: "${rawId}".`)
      }
      allowedModes.add(canonical)
      // 首次显式指定的档案 ID 作为该结构的激活档案
      if (!profileOverrideByMode.has(canonical)) {
        profileOverrideByMode.set(canonical, activeProfile)
      }
    }
    return { allowedModes, profileOverrideByMode, contiguousSlice: null }
  }

  const rawScope = isNotNil(options?.scope) ? options.scope : defaultScope
  const scopeList = isArray(rawScope) ? rawScope : [rawScope]
  if (scopeList.length === 0) {
    return {
      allowedModes: new Set<T_ScaleModeId>(),
      profileOverrideByMode,
      contiguousSlice: [0, 0],
    }
  }

  // 单档连续切片快速路径（高频前置零拷贝）
  if (scopeList.length === 1) {
    const sc = scopeList[0]
    if (!isString(sc) || isNil(SCALE_SCOPE_MODE_MAP[sc as T_ScaleScope])) {
      throw new RangeError(`Unknown scale scope: "${String(sc)}".`)
    }
    if (sc === "major") {
      return { allowedModes: null, profileOverrideByMode, contiguousSlice: [0, 12] }
    }
    if (sc === "minor") {
      return { allowedModes: null, profileOverrideByMode, contiguousSlice: [12, 24] }
    }
    if (sc === "majorMinor") {
      return { allowedModes: null, profileOverrideByMode, contiguousSlice: [0, 24] }
    }
    if (sc === "diatonic") {
      return { allowedModes: null, profileOverrideByMode, contiguousSlice: [0, 84] }
    }
    if (sc === "western") {
      return { allowedModes: null, profileOverrideByMode, contiguousSlice: [0, 132] }
    }
    if (sc === "pentatonic") {
      return { allowedModes: null, profileOverrideByMode, contiguousSlice: [132, 192] }
    }
    return { allowedModes: null, profileOverrideByMode, contiguousSlice: [0, SCALE_POOL.length] }
  }

  const allowedModes = new Set<T_ScaleModeId>()
  for (const sc of scopeList) {
    const modeList = SCALE_SCOPE_MODE_MAP[sc as T_ScaleScope]
    if (!isString(sc) || isNil(modeList)) {
      throw new RangeError(`Unknown scale scope: "${String(sc)}".`)
    }
    for (const m of modeList) allowedModes.add(m)
  }

  return { allowedModes, profileOverrideByMode, contiguousSlice: null }
}

/** 根据 activeProfileId 取得中文名与展示名 */
export const getActiveProfileCnName = (
  profileId: T_ScaleProfileId,
): string => SCALE_PROFILE_MAP[profileId].cnName

/** 获取 T_ScaleDegreeNum 安全的级数转换 */
export const toScaleDegreeNum = (d: number): T_ScaleDegreeNum =>
  d as T_ScaleDegreeNum
