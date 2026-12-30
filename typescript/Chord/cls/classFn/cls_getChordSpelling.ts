import { isNil, isNotNil } from "es-toolkit/predicate"
import { ChordError } from "@common/processError/errorTypes"
import type { T_IntervalType } from "@common/static/INTERVAL_TYPES"
import type { T_AlterValue, T_NoteStep } from "@common/static/NOTE_TYPES"
import { Interval } from "@interval/cls/IntervalClass"
import { Note } from "@note/cls/NoteClass"
import type { T_ChordIntervalNum } from "@chord-formula/static/deriveSkeleton"

export interface I_ChordDegreeNote {
  degree: 1 | T_ChordIntervalNum
  step: T_NoteStep
  alter: T_AlterValue
  /** 相对根音逻辑八度的跨 C 界八度偏移（纯整数七进制进位 0 / 1 / 2） */
  octaveOffset: number
  pianoKeyId: number
}

export interface I_ChordSpelling {
  rootStep: T_NoteStep
  rootAlter: T_AlterValue
  /** 按度数升序（根音 1 开头）的具体五线谱音名列表 */
  notes: readonly I_ChordDegreeNote[]
  /** 度数 → 具体音名映射 */
  degreeNotes: Partial<Record<1 | T_ChordIntervalNum, I_ChordDegreeNote>>
  /** 自然音个数（alter === 0） */
  naturalNotesNum: number
  /** 变化音个数（alter !== 0） */
  alteredNotesNum: number
  /** 单升/单降音个数（|alter| === 1） */
  singleAlteredNum: number
  /** 重升/重降音个数（|alter| === 2） */
  doubleAlteredNum: number
  /** 全和弦变音半音有符号代数和（∑ alter） */
  alterSum: number
  /** 全和弦变音半音绝对值总和（∑ |alter|） */
  absAlterSum: number
  /** 理论拼写标记：含重升降（doubleAlteredNum > 0）或全部音均带变音（naturalNotesNum === 0）时为 true */
  isTheoretical: boolean
  /** 等音替换根音建议：当 isTheoretical 为 true 且同键存在更简合法拼写时指向该首选等音根音，否则为 null */
  enharmonicRoot: readonly [T_NoteStep, T_AlterValue] | null
}

const LETTERS: readonly T_NoteStep[] = ["C", "D", "E", "F", "G", "A", "B"]
const SEMI_OF_STEP: Record<T_NoteStep, number> = {
  C: 0,
  D: 2,
  E: 4,
  F: 5,
  G: 7,
  A: 9,
  B: 11,
}

/** 17 个标准 isNormal === true 根音（白键唯一自然根音，黑键一升一降；杜绝白键异名篡夺首选） */
const NORMAL_CHORD_ROOTS: Record<
  number,
  ReadonlyArray<readonly [T_NoteStep, T_AlterValue]>
> = {
  0: [["C", 0]],
  1: [
    ["C", 1],
    ["D", -1],
  ],
  2: [["D", 0]],
  3: [
    ["D", 1],
    ["E", -1],
  ],
  4: [["E", 0]],
  5: [["F", 0]],
  6: [
    ["F", 1],
    ["G", -1],
  ],
  7: [["G", 0]],
  8: [
    ["G", 1],
    ["A", -1],
  ],
  9: [["A", 0]],
  10: [
    ["A", 1],
    ["B", -1],
  ],
  11: [["B", 0]],
}

const formatStepAlterText = (step: string, alter: number): string => {
  if (alter === 0) return step
  if (alter > 0) return `${step}${"♯".repeat(alter)}`
  return `${step}${"♭".repeat(Math.abs(alter))}`
}

interface I_ChordSpellingCore extends Omit<I_ChordSpelling, "enharmonicRoot"> {
  enharmonicRoot: readonly [T_NoteStep, T_AlterValue] | null
}

/**
 * 确定性七进制推导单套和弦拼写（spec/04 §4.2）；任一度触发 |alter| >= 3 返回 null
 */
const deriveChordSpellingCore = (
  rootPianoKeyId: number,
  intervalList: readonly [T_IntervalType, number][],
  rootStep: T_NoteStep,
  rootAlter: T_AlterValue,
): I_ChordSpellingCore | null => {
  const rootStepIndex = LETTERS.indexOf(rootStep)
  const rootRaw = SEMI_OF_STEP[rootStep] + rootAlter

  const rootNote: I_ChordDegreeNote = {
    degree: 1,
    step: rootStep,
    alter: rootAlter,
    octaveOffset: 0,
    pianoKeyId: rootPianoKeyId,
  }

  const notes: I_ChordDegreeNote[] = [rootNote]
  const degreeNotes: Partial<Record<1 | T_ChordIntervalNum, I_ChordDegreeNote>> =
    {
      1: rootNote,
    }

  let naturalNotesNum = 0
  let alteredNotesNum = 0
  let singleAlteredNum = 0
  let doubleAlteredNum = 0
  let alterSum = 0
  let absAlterSum = 0

  const recordAlter = (alter: T_AlterValue): void => {
    if (alter === 0) {
      naturalNotesNum++
    } else {
      alteredNotesNum++
      const absA = Math.abs(alter)
      if (absA === 1) singleAlteredNum++
      else if (absA === 2) doubleAlteredNum++
      alterSum += alter
      absAlterSum += absA
    }
  }

  recordAlter(rootAlter)

  for (const [intervalType, degree] of intervalList) {
    const semitoneGap = new Interval(intervalType, degree).semitoneGap
    const step = LETTERS[(rootStepIndex + degree - 1) % 7]
    // 纯整数七进制八度进位，彻底避免 JS Math.round(-1/12) === -0 陷阱
    const octaveOffset = Math.floor((rootStepIndex + degree - 1) / 7)
    const targetRaw = rootRaw + semitoneGap
    const rawAlter = targetRaw - octaveOffset * 12 - SEMI_OF_STEP[step]
    if (Math.abs(rawAlter) >= 3) {
      return null
    }
    const alter = rawAlter as T_AlterValue
    const pianoKeyId = (((targetRaw % 12) + 12) % 12)
    const degKey = degree as T_ChordIntervalNum
    const degNote: I_ChordDegreeNote = {
      degree: degKey,
      step,
      alter,
      octaveOffset,
      pianoKeyId,
    }
    notes.push(degNote)
    degreeNotes[degKey] = degNote
    recordAlter(alter)
  }

  const isTheoretical = doubleAlteredNum > 0 || naturalNotesNum === 0

  return {
    rootStep,
    rootAlter,
    notes,
    degreeNotes,
    naturalNotesNum,
    alteredNotesNum,
    singleAlteredNum,
    doubleAlteredNum,
    alterSum,
    absAlterSum,
    isTheoretical,
    enharmonicRoot: null,
  }
}

const compareChordSpellings = (
  a: I_ChordSpellingCore,
  b: I_ChordSpellingCore,
): number => {
  if (a.doubleAlteredNum !== b.doubleAlteredNum) {
    return a.doubleAlteredNum - b.doubleAlteredNum
  }
  if (a.absAlterSum !== b.absAlterSum) {
    return a.absAlterSum - b.absAlterSum
  }
  if (a.alteredNotesNum !== b.alteredNotesNum) {
    return a.alteredNotesNum - b.alteredNotesNum
  }
  const aFlat = a.alterSum < 0 ? 0 : 1
  const bFlat = b.alterSum < 0 ? 0 : 1
  if (aFlat !== bFlat) return aFlat - bFlat
  return LETTERS.indexOf(a.rootStep) - LETTERS.indexOf(b.rootStep)
}

/**
 * 枚举当前 rootPianoKeyId 下 17 个标准 isNormal 候选根音拼写，剔除 |alter| >= 3 方案并确定性排序
 */
export const computeChordSpellings = (
  rootPianoKeyId: number,
  intervalList: readonly [T_IntervalType, number][],
): readonly I_ChordSpelling[] => {
  const candidates = NORMAL_CHORD_ROOTS[rootPianoKeyId]
  const valid: I_ChordSpellingCore[] = []
  for (const [step, alter] of candidates) {
    const sp = deriveChordSpellingCore(rootPianoKeyId, intervalList, step, alter)
    if (isNotNil(sp)) valid.push(sp)
  }

  valid.sort(compareChordSpellings)

  const preferred = valid[0]
  if (isNotNil(preferred)) {
    for (const sp of valid) {
      if (
        sp.isTheoretical &&
        (preferred.rootStep !== sp.rootStep ||
          preferred.rootAlter !== sp.rootAlter) &&
        (!preferred.isTheoretical || compareChordSpellings(preferred, sp) < 0)
      ) {
        sp.enharmonicRoot = [preferred.rootStep, preferred.rootAlter]
      }
    }
  }

  return valid
}

/**
 * 返回最简首选五线谱和弦拼写（平手时按 prefer 决胜，默认 "flat"）
 */
export const selectPreferredChordSpelling = (
  rootPianoKeyId: number,
  spellings: readonly I_ChordSpelling[],
  prefer: "flat" | "sharp" = "flat",
): I_ChordSpelling => {
  if (spellings.length === 0) {
    throw new ChordError(
      `No valid Layer-3 spelling exists for chord on pianoKeyId=${rootPianoKeyId}.`,
    )
  }
  const top = spellings[0]
  if (prefer === "sharp") {
    const sharpTie = spellings.find(
      s =>
        s.doubleAlteredNum === top.doubleAlteredNum &&
        s.absAlterSum === top.absAlterSum &&
        s.alteredNotesNum === top.alteredNotesNum &&
        s.alterSum > 0,
    )
    if (isNotNil(sharpTie)) return sharpTie
  }
  return top
}

/**
 * 按指定根音音名 (step, alter?) 获取第三层和弦拼写（接受全部 35 个 |rootAlter| <= 2 根音）
 */
export const computeChordSpellingForRoot = (
  rootPianoKeyId: number,
  intervalList: readonly [T_IntervalType, number][],
  spellings: readonly I_ChordSpelling[],
  step: T_NoteStep,
  alter?: T_AlterValue,
): I_ChordSpelling => {
  const stepBase = SEMI_OF_STEP[step]
  if (isNil(stepBase)) {
    throw new ChordError(`Invalid note step: "${String(step)}".`)
  }

  const preferred = spellings[0]
  const suggestText = isNotNil(preferred)
    ? formatStepAlterText(preferred.rootStep, preferred.rootAlter)
    : ""

  let wantedAlter: number
  if (isNil(alter)) {
    const diff = ((rootPianoKeyId - stepBase) % 12 + 12) % 12
    wantedAlter = diff > 6 ? diff - 12 : diff
  } else {
    wantedAlter = alter
  }

  if (!Number.isInteger(wantedAlter) || Math.abs(wantedAlter) > 2) {
    throw new ChordError(
      `Root spelling ${formatStepAlterText(step, wantedAlter)} exceeds |alter| <= 2 for pianoKeyId=${rootPianoKeyId}` +
        (suggestText ? `; try enharmonic root ${suggestText}.` : "."),
    )
  }

  const derivedKeyId = (((stepBase + wantedAlter) % 12) + 12) % 12
  if (derivedKeyId !== rootPianoKeyId) {
    throw new ChordError(
      `Root spelling ${formatStepAlterText(step, wantedAlter)} (pianoKeyId=${derivedKeyId}) does not match chord rootPianoKeyId=${rootPianoKeyId}` +
        (suggestText ? `; try enharmonic root ${suggestText}.` : "."),
    )
  }

  const cached = spellings.find(
    s => s.rootStep === step && s.rootAlter === wantedAlter,
  )
  if (isNotNil(cached)) {
    return cached
  }

  const derived = deriveChordSpellingCore(
    rootPianoKeyId,
    intervalList,
    step,
    wantedAlter as T_AlterValue,
  )
  if (isNil(derived)) {
    throw new ChordError(
      `Chord spelling with root ${formatStepAlterText(step, wantedAlter)} does not exist in Layer 3 (requires |alter| >= 3)` +
        (suggestText ? `; try enharmonic root ${suggestText}.` : "."),
    )
  }

  if (
    derived.isTheoretical &&
    isNotNil(preferred) &&
    (preferred.rootStep !== derived.rootStep ||
      preferred.rootAlter !== derived.rootAlter) &&
    (!preferred.isTheoretical || compareChordSpellings(preferred, derived) < 0)
  ) {
    derived.enharmonicRoot = [preferred.rootStep, preferred.rootAlter]
  }

  return derived
}

/**
 * 将第三层 I_ChordSpelling 按指定根音八度实例化为精确八度 Note[]（spec/04 §4.2）
 */
export const spellingToNotes = (
  spelling: I_ChordSpelling,
  rootOctave: number = 4,
): Note[] => {
  return spelling.notes.map(
    n => new Note(n.step, n.alter, rootOctave + n.octaveOffset),
  )
}
