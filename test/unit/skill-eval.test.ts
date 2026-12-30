import { spawnSync } from "node:child_process"
import { readFileSync } from "node:fs"
import { resolve } from "node:path"
import { describe, expect, it } from "vitest"

const ROOT = resolve(__dirname, "../..")
const EVAL_SCRIPT = resolve(ROOT, "skills/music12/scripts/eval.mjs")
const BUNDLE_FILE = resolve(ROOT, "skills/music12/scripts/music12.bundle.mjs")
const API_DTS_FILE = resolve(ROOT, "skills/music12/references/api.d.ts")

function runEval(args: string[], stdin?: string) {
  return spawnSync(process.execPath, [EVAL_SCRIPT, ...args], {
    cwd: ROOT,
    input: stdin,
    encoding: "utf-8",
  })
}

describe("skills/music12 dual-engine eval.mjs & bundle", () => {
  it("exports every runtime class, function, and constant declared in references/api.d.ts", async () => {
    const dts = readFileSync(API_DTS_FILE, "utf-8")
    const declaredNames: string[] = []
    const regex = /^export declare (?:class|function|const)\s+([A-Za-z0-9_]+)/gm
    let match: RegExpExecArray | null
    while ((match = regex.exec(dts)) !== null) {
      const symbol = match[1]
      if (symbol !== "INPUT" && symbol !== "m12") {
        declaredNames.push(symbol)
      }
    }

    expect(declaredNames.length).toBeGreaterThanOrEqual(28)
    const bundleMod = (await import(BUNDLE_FILE)) as Record<string, unknown>
    for (const sym of declaredNames) {
      expect(bundleMod[sym], `Missing bundle export for api.d.ts symbol: ${sym}`).toBeDefined()
    }
  })

  it("evaluates single-line expressions without explicit return and serializes class instances", () => {
    const res = runEval(['Chord.fromSymbol("Cmaj9#11")'])
    expect(res.status).toBe(0)
    const parsed = JSON.parse(res.stdout)
    expect(parsed.rootPianoKeyId).toBe(0)
    expect(parsed.skeletonId).toBe("maj7")
    expect(parsed.matchedFormulaId).toBe("maj9#11")
    expect(parsed.decorations).toEqual({ "9": "maj", "11": "aug" })
    expect(parsed.pianoKeyIds).toEqual([0, 4, 7, 11, 2, 6])
  })

  it("executes multi-step longitudinal song progression script via stdin + --input", () => {
    const progression = ["Cmaj9", "A7b9", "Dm9", "G13b9", "Fm6", "Db7#11"]
    const script = `
      const scale = new Scale(0, "NATURAL_MAJOR")
      const keyCtx = { tonicPianoKeyId: 0, mode: "major" }
      return INPUT.map(sym => {
        const c = Chord.fromSymbol(sym)
        const sk = c.toSkeleton()
        const sp = c.getPreferredSpelling("flat")
        return {
          symbol: sym,
          skeleton: sk.skeletonId,
          allInScale: (c.keyMask & ~scale.keyMask) === 0,
          skeletonInScale: (sk.keyMask & ~scale.keyMask) === 0,
          roman: formatChordDegree(c, keyCtx, { system: "roman", qualityStyle: "jazz" }),
          beginner: formatChordSymbol(simplifyChord(c, 2), { keyContext: keyCtx }),
          rootStaff: sp.rootStep + sp.rootAlter,
        }
      })
    `
    const res = runEval(["--input", JSON.stringify(progression)], script)
    expect(res.status).toBe(0)
    const rows = JSON.parse(res.stdout)
    expect(rows).toHaveLength(6)
    expect(rows[0]).toMatchObject({
      symbol: "Cmaj9",
      skeleton: "maj7",
      allInScale: true,
      skeletonInScale: true,
    })
    // G13b9 in C Major: dom7 skeleton (G-B-D-F) is in scale, b9 (Ab) is out of scale!
    expect(rows[3]).toMatchObject({
      symbol: "G13b9",
      skeleton: "dom7",
      allInScale: false,
      skeletonInScale: true,
      beginner: "G7",
    })
    // Fm6 in C Major: skeleton min6 (F-Ab-C-D) is not in C Major
    expect(rows[4]).toMatchObject({
      symbol: "Fm6",
      skeleton: "min6",
      allInScale: false,
      skeletonInScale: false,
    })
  })

  it("distinguishes Western Dorian characteristic degree vs Chinese heptatonic passing degrees", () => {
    const script = `
      return ["DORIAN", "YA_YUE_YU", "QING_YUE_SHANG", "YAN_YUE_ZHI"].map(id => {
        const s = new Scale(2, id)
        return {
          profileId: s.profileId,
          canonicalModeId: s.scaleModeId,
          system: s.profile.system,
          deg6: s.profile.degrees[6],
        }
      })
    `
    const res = runEval([], script)
    expect(res.status).toBe(0)
    const rows = JSON.parse(res.stdout)
    expect(rows[0]).toMatchObject({
      profileId: "DORIAN",
      canonicalModeId: "DORIAN",
      deg6: { role: "characteristic" },
    })
    expect(rows[1]).toMatchObject({
      profileId: "YA_YUE_YU",
      canonicalModeId: "DORIAN",
      deg6: { role: "passing", label: "变徵", tendencyTo: 7 },
    })
  })

  it("returns exit code 1 and descriptive ChordError message on invalid Layer-3 |alter| >= 3 spelling", () => {
    const res = runEval(['new Chord(4, "dim7").getSpelling("F", -1)'])
    expect(res.status).toBe(1)
    expect(res.stderr).toContain("ChordError")
  })

  it("supports Interval, Note lookup, KeySignature, circleOfFifths, and Base12Radix in eval.mjs", () => {
    const script = `
      const iv = new Interval("aug+", 4)
      const notes = getNoteByPianoKeyId(1)
      const dist = getKeySignatureDistance({
        from: { step: "C", alter: 0 },
        to: { step: "E", alter: 0 },
      })
      const fifth = circleOfFifths.getFifthCircleByAlter(-2)
      const r12 = new Base12Radix(14)
      return {
        semitoneGap: iv.semitoneGap,
        noteList: notes.map(n => n.simpleDescription),
        dist,
        fifth,
        r12,
      }
    `
    const res = runEval([], script)
    expect(res.status).toBe(0)
    const parsed = JSON.parse(res.stdout)
    expect(parsed.semitoneGap).toBe(7)
    expect(parsed.noteList).toEqual(["C♯4", "D♭4"])
    expect(parsed.dist).toBe(4)
    expect(parsed.fifth.location).toBe(10)
    expect(parsed.fifth.majCircle[0]).toMatchObject({ actualNoteStep: "B", actualNoteAlter: -1, rawStaveAlters: -2 })
    expect(parsed.r12).toEqual({ radixBase: 12, base10: 14, digitPair: [1, 2] })
  })
})
