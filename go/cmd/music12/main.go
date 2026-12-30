package main

// music12 CLI —— 乐理引擎的 JSON-over-CLI 入口。
//
// 定位：作为 agent skill 的执行层，被 SKILL.md 声明后由任意 agent 调用。
// 移植契约：纯计算、零第三方依赖（仅 std）；行为以 TS 实测为最高裁决。
//
// 结构：domain + verb 两级派发（如 music12 note create / music12 chord find），
// 保留无动词的顶层快捷命令（find / find-scale / formulas / modes / fifth /
// constants / version）。
import (
	"fmt"
	"os"
)

// cliVersion 用变量而非常量：goreleaser 通过 -X main.cliVersion 注入构建版本。
var cliVersion = "6.0.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	domain := os.Args[1]
	rest := os.Args[2:]

	var err error
	switch domain {
	case "version":
		fmt.Println(cliVersion)
		return
	case "help", "-h", "--help":
		usage()
		return
	case "find": // 顶层快捷：等价 chord find
		err = runChordFind(rest)
	case "find-scale": // 顶层快捷：等价 scale find
		err = runScaleFind(rest)
	case "formulas": // 顶层快捷：等价 chord formulas
		err = runChordFormulas(rest)
	case "modes": // 顶层快捷：等价 scale modes
		err = runScaleModes(rest)
	case "fifth": // 无动词命令
		err = runFifth(rest)
	case "constants": // 无动词命令
		err = runConstants(rest)
	default:
		if len(rest) < 1 {
			usage()
			err = fmt.Errorf("缺少动词（如 music12 %s create）", domain)
			break
		}
		verb := rest[0]
		verbArgs := rest[1:]
		switch domain {
		case "note":
			err = dispatchNote(verb, verbArgs)
		case "interval":
			err = dispatchInterval(verb, verbArgs)
		case "chord":
			err = dispatchChord(verb, verbArgs)
		case "scale":
			err = dispatchScale(verb, verbArgs)
		case "keysig":
			err = dispatchKeysig(verb, verbArgs)
		case "radix":
			err = dispatchRadix(verb, verbArgs)
		default:
			usage()
			err = fmt.Errorf("未知命令域 %q", domain)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `music12 v6.0.0 —— 乐理计算 CLI（三层递进模型，pianoKeyId 为一等公民）

用法: music12 <domain> <verb> [flags]   或顶层快捷命令

域与动词:
  note     create from-key move gap between random
  interval create from-semitone slide degree pure
  chord    create find parse format simplify degree spellings
           notes-in chroma find-weighted transform formulas
  scale    create spellings profiles degree-chord all-chords
           find notes-in degree-of by-degrees note-by-degree
           mode-info modes
  keysig   note alters scale relative enharmonic neighbors distance
  radix    base7 base12 step interval

顶层快捷:
  find --midi 60,64,67        等价 chord find
  find-scale --keys 0,2,4     等价 scale find
  formulas / modes            公式与调式清单
  fifth --position 0          五度圈
  constants                   常量表速查（18 骨架 / 97 公式 / 45 调式 / 63 档案）
  version

所有命令输出 JSON 到 stdout；错误输出到 stderr 并以退出码 1 结束。
`)
}
