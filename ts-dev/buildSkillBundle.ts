import { readFileSync, writeFileSync } from "node:fs"
import { dirname, resolve } from "node:path"
import { fileURLToPath, pathToFileURL } from "node:url"
import { build } from "vite"

const __dirname = dirname(fileURLToPath(import.meta.url))
const ROOT = resolve(__dirname, "..")
const OUT_DIR = resolve(ROOT, "skills/music12/scripts")
const OUT_FILE = resolve(OUT_DIR, "music12.bundle.mjs")

const REQUIRED_EXPORTS = [
  "Note",
  "PianoKey",
  "Interval",
  "Chord",
  "Scale",
  "findChord",
  "findByHash",
  "findByScaleHash",
  "findNotesInChords",
  "findNotesInScales",
  "findScaleByDegreePositions",
  "parseChordSymbol",
  "parsedChordToChord",
  "formatChordSymbol",
  "simplifyChord",
  "formatChordDegree",
  "scoreChroma",
  "findChordWeighted",
  "spellingToNotes",
  "resolveScaleModeId",
  "resolveScaleProfileId",
  "getScaleProfiles",
  "getScaleProfileById",
  "getScaleModeMetaById",
  "getScaleModeByTags",
  "getChordFormulaMetaById",
  "getChordFormulaByTags",
  "SKELETON_IDS",
  "TRIAD_SKELETON_IDS",
  "SCALE_MODE_IDS",
  "SCALE_PROFILE_IDS",
  "getNote",
  "getInterval",
  "getChord",
  "getScale",
  "circleOfFifths",
] as const

export async function buildSkillBundle(): Promise<void> {
  await build({
    configFile: false,
    logLevel: "warn",
    resolve: {
      alias: {
        "@music12": resolve(ROOT, "typescript"),
        "@note": resolve(ROOT, "typescript/Note"),
        "@interval": resolve(ROOT, "typescript/Interval"),
        "@scale": resolve(ROOT, "typescript/Scale"),
        "@chord": resolve(ROOT, "typescript/Chord"),
        "@chord-formula": resolve(ROOT, "typescript/ChordFormula"),
        "@scale-mode": resolve(ROOT, "typescript/ScaleMode"),
        "@circle-of-fifths": resolve(ROOT, "typescript/CircleOfFifths"),
        "@find": resolve(ROOT, "typescript/Find"),
        "@pianokey": resolve(ROOT, "typescript/PianoKey"),
        "@key-signature": resolve(ROOT, "typescript/KeySignature"),
        "@common": resolve(ROOT, "typescript/common"),
        "@factory": resolve(ROOT, "typescript/factory"),
        "@static-data": resolve(ROOT, "static-data"),
      },
      extensions: [".ts", ".tsx", ".js", ".jsx", ".json"],
    },
    esbuild: {
      minifyIdentifiers: false,
      minifyWhitespace: true,
      minifySyntax: true,
      legalComments: "none",
    },
    build: {
      lib: {
        entry: resolve(ROOT, "ts-dev/skillEntry.ts"),
        formats: ["es"],
        fileName: () => "music12.bundle.mjs",
      },
      rollupOptions: {
        external: [],
      },
      minify: "esbuild",
      sourcemap: false,
      outDir: OUT_DIR,
      emptyOutDir: false,
    },
  })

  // Normalize LF endings and deterministic trailing newline
  const content = readFileSync(OUT_FILE, "utf-8").replace(/\r\n/g, "\n").trimEnd() + "\n"
  writeFileSync(OUT_FILE, content, "utf-8")

  // Dynamic import smoke verification
  const mod = (await import(pathToFileURL(OUT_FILE).href)) as Record<string, unknown>
  for (const name of REQUIRED_EXPORTS) {
    if (!(name in mod) || mod[name] === undefined) {
      throw new Error(`[buildSkillBundle] Missing required export "${name}" in music12.bundle.mjs`)
    }
  }

  const sizeKb = (Buffer.byteLength(content, "utf-8") / 1024).toFixed(1)
  console.log(`[buildSkillBundle] skills/music12/scripts/music12.bundle.mjs (${sizeKb} KB, ${Object.keys(mod).length} exports) ✓`)
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  buildSkillBundle().catch(err => {
    console.error(err)
    process.exit(1)
  })
}
