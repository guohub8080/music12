#!/usr/bin/env node
/**
 * music12 Skill 纵向代码组合执行器（Zero-Install ESM Runner）
 *
 * 用法：
 *   1. Heredoc 标准输入（推荐，彻底免除 Bash 引号与 #/! 转义问题）：
 *      node scripts/eval.mjs << 'EOF'
 *      const key = new Scale(0, "NATURAL_MAJOR")
 *      return ["Cmaj9", "A7b9", "Dm9", "G13b9"].map(s => {
 *        const c = Chord.fromSymbol(s)
 *        return { s, roman: formatChordDegree(c, { tonicPianoKeyId: 0, mode: "major" }) }
 *      })
 *      EOF
 *
 *   2. 单行表达式或代码参数（单行表达式无需写 return）：
 *      node scripts/eval.mjs 'Chord.fromSymbol("Cmaj9#11").getPreferredSpelling()'
 *
 *   3. 外部脚本文件 + JSON 输入数据（脚本内直接读取全局变量 INPUT）：
 *      node scripts/eval.mjs --file analyze.js --input '["Cmaj7","Dm7","G7"]'
 *      node scripts/eval.mjs --input song.json << 'EOF'
 *      return INPUT.chords.map(s => simplifyChord(parseChordSymbol(s), 2))
 *      EOF
 */
import { existsSync, readFileSync } from "node:fs"
import { resolve } from "node:path"
import * as m12 from "./music12.bundle.mjs"

const AsyncFunction = Object.getPrototypeOf(async function () {}).constructor

function printHelp() {
  process.stdout.write(
    [
      "Usage:",
      "  node eval.mjs '<js-expression-or-statements>'",
      "  node eval.mjs [--input <json-or-path>] << 'EOF'",
      "    // All music12 exports (Note, PianoKey, Interval, Chord, Scale, findChord,",
      "    // parseChordSymbol, formatChordSymbol, simplifyChord, formatChordDegree,",
      "    // scoreChroma, findChordWeighted, findNotesInChords, findNotesInScales,",
      "    // spellingToNotes, ...) and namespace `m12` + `INPUT` are pre-injected.",
      "    return Chord.fromSymbol('Cmaj9#11').getPreferredSpelling()",
      "  EOF",
      "  node eval.mjs --file <script.js> [--input <json-or-path>] [--compact]",
      "",
    ].join("\n"),
  )
}

function parseInputPayload(raw) {
  const trimmed = raw.trim()
  if (
    !trimmed.startsWith("{") &&
    !trimmed.startsWith("[") &&
    !trimmed.startsWith('"') &&
    existsSync(resolve(process.cwd(), trimmed))
  ) {
    return JSON.parse(readFileSync(resolve(process.cwd(), trimmed), "utf-8"))
  }
  return JSON.parse(raw)
}

function parseCliArgs(argv) {
  let codeArg = null
  let filePath = null
  let inputData = undefined
  let compact = false

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i]
    if (arg === "--help" || arg === "-h") {
      printHelp()
      process.exit(0)
    } else if (arg === "--compact" || arg === "-c") {
      compact = true
    } else if (arg === "--file" || arg === "-f") {
      if (i + 1 >= argv.length) {
        throw new Error("Missing script path after --file")
      }
      filePath = argv[++i]
    } else if (arg.startsWith("--file=")) {
      filePath = arg.slice("--file=".length)
    } else if (arg === "--input" || arg === "-i") {
      if (i + 1 >= argv.length) {
        throw new Error("Missing JSON string or file path after --input")
      }
      inputData = parseInputPayload(argv[++i])
    } else if (arg.startsWith("--input=")) {
      inputData = parseInputPayload(arg.slice("--input=".length))
    } else if (arg === "-e" || arg === "--eval") {
      if (i + 1 >= argv.length) {
        throw new Error("Missing JS code after --eval")
      }
      codeArg = argv[++i]
    } else if (codeArg === null) {
      codeArg = arg
    } else {
      throw new Error(`Unexpected extra argument: ${arg}`)
    }
  }

  return { codeArg, filePath, inputData, compact }
}

function readStdinSync() {
  if (process.stdin.isTTY) {
    return ""
  }
  return readFileSync(0, "utf-8")
}

function serializeMusic12Value(_key, value) {
  if (value === null || value === undefined) {
    return value
  }
  if (value instanceof m12.Chord) {
    const activeDecorations = {}
    for (const [deg, itv] of Object.entries(value.decorations)) {
      if (itv !== undefined) {
        activeDecorations[deg] = itv
      }
    }
    return {
      rootPianoKeyId: value.rootPianoKeyId,
      skeletonId: value.skeletonId,
      triadSkeletonId: value.triadSkeletonId,
      matchedFormulaId: value.matchedFormulaId,
      scoreSymbol: value.scoreSymbol,
      cnName: value.cnName,
      isSkeleton: value.isSkeleton,
      decorations: activeDecorations,
      pianoKeyIds: value.pianoKeyIds,
      pianoKeyIdsSorted: value.pianoKeyIdsSorted,
      keyMask: value.keyMask,
      degreeToPianoKeyId: value.degreeToPianoKeyId,
      notesNum: value.notesNum,
    }
  }
  if (value instanceof m12.Scale) {
    return {
      rootPianoKeyId: value.rootPianoKeyId,
      scaleModeId: value.scaleModeId,
      profileId: value.profileId,
      modeName: value.modeName,
      tonicQuality: value.tonicQuality,
      pianoKeyIds: value.pianoKeyIds,
      pianoKeyIdsSorted: value.pianoKeyIdsSorted,
      keyMask: value.keyMask,
      degreeToPianoKeyId: value.degreeToPianoKeyId,
      degreeAlterations: value.degreeAlterations,
    }
  }
  if (value instanceof m12.Note) {
    return {
      step: value.step,
      alter: value.alter,
      octave: value.octave,
      artName: value.artName,
      simpleDescription: value.simpleDescription,
      pianoKeyId: value.pianoKeyId,
      pitchValue: value.pitchValue,
      fifthValue: value.fifthValue,
      isNormal: value.isNormal,
      isBlack: value.isBlack,
    }
  }
  if (value instanceof m12.Interval) {
    return {
      type: value.type,
      num: value.num,
      cnPrefix: value.cnPrefix,
      simpleDescription: value.simpleDescription,
      semitoneGap: value.semitoneGap,
      isNatural: value.isNatural,
      factOctaveGap: value.factOctaveGap,
    }
  }
  if (value instanceof m12.PianoKey) {
    return {
      pianoKeyId: value.pianoKeyId,
      octave: value.octave,
      pitchValue: value.pitchValue,
      isBlack: value.isBlack,
    }
  }
  if (m12.circleOfFifths && value instanceof m12.circleOfFifths.CircleOfFifths) {
    return {
      location: value.location,
      circleNumber: value.circleNumber,
      majCircle: value.majCircle,
      minCircle: value.minCircle,
    }
  }
  if (m12.SemitoneRadix && value instanceof m12.SemitoneRadix) {
    return {
      base10: value.base10,
      octave: value.octave,
      location: value.location,
      digitPair: value.digitPair,
    }
  }
  if (m12.StepRadix && value instanceof m12.StepRadix) {
    return {
      base10: value.base10,
      octave: value.octave,
      step: value.step,
      stepId: value.stepId,
      digitPair: value.digitPair,
    }
  }
  if (m12.IntervalRadix && value instanceof m12.IntervalRadix) {
    return {
      base10: value.base10,
      octave: value.octave,
      intervalNum: value.intervalNum,
      intervalNumWithinOctave: value.intervalNumWithinOctave,
      digitPair: value.digitPair,
    }
  }
  if (m12.ScaleRadix && value instanceof m12.ScaleRadix) {
    return {
      base10: value.base10,
      octave: value.octave,
      scaleDegree: value.scaleDegree,
      totalScaleDegrees: value.totalScaleDegrees,
      digitPair: value.digitPair,
    }
  }
  if (m12.Radix && value instanceof m12.Radix) {
    return {
      radixBase: value.radixBase,
      base10: value.base10,
      digitPair: value.digitPair,
    }
  }
  if (value instanceof Map) {
    return Object.fromEntries(value.entries())
  }
  if (value instanceof Set) {
    return Array.from(value.values())
  }
  if (typeof value === "bigint") {
    return Number(value)
  }
  return value
}

function compileUserScript(paramNames, source) {
  const trimmed = source.trim()
  const stripped = trimmed.replace(/;+\s*$/, "")
  try {
    return new AsyncFunction(...paramNames, `"use strict";\nreturn (\n${stripped}\n);`)
  } catch (err) {
    if (!(err instanceof SyntaxError)) {
      throw err
    }
    return new AsyncFunction(...paramNames, `"use strict";\n${trimmed}`)
  }
}

async function main() {
  const { codeArg, filePath, inputData, compact } = parseCliArgs(process.argv.slice(2))

  let source = ""
  if (filePath !== null) {
    source = readFileSync(resolve(process.cwd(), filePath), "utf-8")
  } else if (codeArg !== null) {
    source = codeArg
  } else {
    source = readStdinSync()
  }

  if (!source.trim()) {
    printHelp()
    process.exit(1)
  }

  const injectedEntries = Object.entries(m12).filter(
    ([name]) => name !== "default" && /^[A-Za-z_$][A-Za-z0-9_$]*$/.test(name),
  )
  const paramNames = ["m12", "INPUT", ...injectedEntries.map(([name]) => name)]
  const paramValues = [m12, inputData, ...injectedEntries.map(([, val]) => val)]

  const fn = compileUserScript(paramNames, source)
  const result = await fn(...paramValues)

  if (result !== undefined) {
    const json = JSON.stringify(result, serializeMusic12Value, compact ? 0 : 2)
    process.stdout.write(`${json}\n`)
  }
}

main().catch(err => {
  const name = err && err.name ? err.name : "Error"
  const msg = err && err.message ? err.message : String(err)
  process.stderr.write(`[music12 eval ${name}] ${msg}\n`)
  if (err && err.stack) {
    const firstUserFrame = err.stack
      .split("\n")
      .slice(1)
      .find(line => line.includes("eval") || line.includes("<anonymous>"))
    if (firstUserFrame) {
      process.stderr.write(`${firstUserFrame}\n`)
    }
  }
  process.exit(1)
})
