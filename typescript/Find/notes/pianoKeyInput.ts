import { isArray } from "es-toolkit/compat"
import { isNil, isNotNil, isNumber, isString } from "es-toolkit/predicate"
import { keyMaskFromIds } from "@common/keyMask"

export type T_PianoKeySymbol =
  | "C"
  | "P"
  | "D"
  | "Q"
  | "E"
  | "F"
  | "X"
  | "G"
  | "Y"
  | "A"
  | "Z"
  | "B"

/** 接受 0–11 整数 pianoKeyId，或 12 个单字母位置符号（大小写不敏感，如 "c" → "C"） */
export type T_PianoKeyInput = number | string

export const PIANO_KEY_SYMBOLS: readonly T_PianoKeySymbol[] = [
  "C",
  "P",
  "D",
  "Q",
  "E",
  "F",
  "X",
  "G",
  "Y",
  "A",
  "Z",
  "B",
] as const

const SYMBOL_TO_ID: Record<string, number> = {
  C: 0,
  P: 1,
  D: 2,
  Q: 3,
  E: 4,
  F: 5,
  X: 6,
  G: 7,
  Y: 8,
  A: 9,
  Z: 10,
  B: 11,
}

/**
 * 将单个 pianoKeyId (0–11) 或单字母位置符号归一为 0–11 整数；
 * 拒绝越界整数或带五线谱升降号的歧义音名（如 "C#", "Bb", "B#"）
 */
export const normalizeSinglePianoKeyInput = (
  input: T_PianoKeyInput,
  label: string = "pianoKey",
): number => {
  if (isNumber(input)) {
    if (!Number.isInteger(input) || input < 0 || input > 11) {
      throw new RangeError(
        `${label} must be an integer between 0 and 11 (got ${String(input)}).`,
      )
    }
    return input
  }
  if (isString(input)) {
    const sym = input.trim().toUpperCase()
    const id = SYMBOL_TO_ID[sym]
    if (isNil(id)) {
      throw new RangeError(
        `Invalid ${label} symbol "${input}": expected one of C/P/D/Q/E/F/X/G/Y/A/Z/B (accidental note names like C# or Bb are rejected).`,
      )
    }
    return id
  }
  throw new RangeError(
    `Invalid ${label}: expected pianoKeyId (0–11) or single-letter symbol.`,
  )
}

/**
 * 归一化单音或多音键位输入，按首次出现顺序去重并产出 12-bit keyMask（spec/06 §6.1）
 */
export const normalizePianoKeyInputs = (
  notes: T_PianoKeyInput | readonly T_PianoKeyInput[],
): { normalizedIds: number[]; inputMask: number } => {
  const list = isArray(notes) ? notes : [notes]
  if (list.length === 0) {
    throw new RangeError("notes must contain at least 1 piano key.")
  }

  const normalizedIds: number[] = []
  const seen = new Set<number>()
  for (const item of list) {
    const id = normalizeSinglePianoKeyInput(item, "note")
    if (!seen.has(id)) {
      seen.add(id)
      normalizedIds.push(id)
    }
  }

  return {
    normalizedIds,
    inputMask: keyMaskFromIds(normalizedIds),
  }
}

/**
 * 构造根音排除集合（单音自动去自身根音 + 多音默认不排除 + excludeRoots 叠加，spec/06 §6.1）
 */
export const buildExcludedRootSet = (
  normalizedIds: readonly number[],
  excludeRoots?: readonly T_PianoKeyInput[],
  includeOwnRoot?: boolean,
): Set<number> => {
  const excluded = new Set<number>()
  if (normalizedIds.length === 1 && includeOwnRoot !== true) {
    excluded.add(normalizedIds[0])
  }
  if (isNotNil(excludeRoots)) {
    if (!isArray(excludeRoots)) {
      throw new RangeError("excludeRoots must be an array of piano keys.")
    }
    for (const r of excludeRoots) {
      excluded.add(normalizeSinglePianoKeyInput(r, "excludeRoots item"))
    }
  }
  return excluded
}
