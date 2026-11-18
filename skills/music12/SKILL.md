---
name: music12
description: 乐理计算引擎——和弦构成/识别、调式音阶、音程/半音计算、调号/五度圈、音符换算的 JSON CLI。Trigger on any mention of chord construction, chord identification, interval or semitone calculation, scale modes, key signatures, circle of fifths, music theory, piano key ids, harmonic analysis, transposition, 或中文的「和弦/音阶/调式/音程/半音/调号/五度圈/乐理/转调/和声分析」, whenever the task needs exact music-theory computation instead of memorized guesses.
---

# music12 skill

一个以 **pianoKeyId（0-11）为一等公民**的乐理引擎，通过单个 Go 二进制以 JSON-over-CLI 暴露全部能力。

核心理念：音名有记谱歧义（C# 还是 Db？），钢琴键编号客观唯一。所有查询以 pianoKeyId 进、拼写信息出。

## 安装（首次使用前执行一次）

分发一律用 GitHub Releases 的预编译二进制（darwin/linux/windows × amd64/arm64），无需 Go 工具链：

```bash
bash "$(dirname "$SKILL_PATH")/scripts/install.sh"
# 或直接:
# bash <(curl -fsSL https://raw.githubusercontent.com/guohub8080/music12/main/skills/music12/scripts/install.sh)
```

装到 ~/.local/bin（可用 MUSIC12_INSTALL_DIR 覆盖），自动探测平台并校验 sha256。
安装后验证：`music12 version` 应输出版本号。

## 命令总览

结构：`music12 <domain> <verb> [flags]`，全部输出两空格缩进 JSON；错误走 stderr + 退出码 1。

**参数顺序自由**：主输入走位置参数、修饰走旗标，两者可任意混排（解析器自动重排）：

```bash
music12 scale degree-chord 7 NATURAL_MAJOR 5 --seventh   # 旗标在位置参数后也生效
music12 keysig relative E --to major
music12 keysig scale -2                                    # 负数直接写（纯数字自动识别，不会被当旗标）
music12 keysig scale --alters=-2                           # 旗标等号形式也支持负值
```

```
note     create from-key move gap between random
interval create from-semitone slide degree pure
chord    create find transform formulas
scale    create degree-chord all-chords find notes-in notes-in-all
         degree-of degree-in-all by-degrees note-by-degree root-note
         alter-sum mode-info modes
keysig   note alters scale relative enharmonic neighbors distance
radix    base7 base12 step interval
顶层快捷  find find-scale formulas modes fifth constants version
```

## note —— 音符换算

```bash
music12 note create --step C --alter 0 --octave 4      # C4 → pianoKeyId 0, pitchValue 48
music12 note create --step F --alter 1 --octave 5      # F#5 → pianoKeyId 6, pitchValue 66
music12 note from-key --id 1                           # 黑键 1 的 C#/Db 双拼写
music12 note from-key --id 1 --complex                 # 连双升双降拼法一起给
music12 note move --step C --octave 4 --move 3         # 半音移动 → 键 3 + 各拼写
music12 note move --step B --alter 1 --octave 4 --move -2  # B#4 下行 2 半音
music12 note gap --base 0 --target 3                   # 上行键距 3
music12 note between --step1 C --step2 G               # 两音间音程（纯五度，semitoneDelta 7）
music12 note random --kind black --octaves 3,4         # 随机黑键，八度限 3 或 4
```

`--alter`：0=还原 1=升 -1=降。`--kind`：normal（默认，常用 17 拼法）white black casual（全 35 拼法）；`--complex` 含复杂拼法。`pitchValue` 按逻辑八度约定（C5=60）。

## interval —— 音程计算

```bash
music12 interval create --type maj --num 3             # 大三度 → semitoneGap 4
music12 interval create --type P --num 12              # 纯十二度 → 1 八度 + 纯五度
music12 interval from-semitone --semitone 4            # 4 半音 → maj3（候选列表）
music12 interval from-semitone --semitone -3           # 下行 3 半音
music12 interval slide --type maj --move 1             # 大→增（2367 家族滑动）
music12 interval slide --type P --move -1              # 纯→减（145 家族滑动）
music12 interval degree --from C --to E                # 音级距离 → degree 3
music12 interval degree --from E --to C --descending   # 下行
music12 interval pure --num 5                          # 纯音程判定（1/4/5 度为 true）
```

## chord —— 和弦构成与识别

```bash
music12 chord create --root 0 --formula dom7
music12 chord create --root 0 --formula dom7 --set '#5,b9'   # 升五降九，链式变换
music12 chord create --root 2 --formula maj7 --omit 5        # 省略五度
music12 chord create --root 7 --formula dom7 --sus 4         # sus4
music12 chord find --midi 60,64,67,70                 # 反向识别（哈希直查，等和弦并列）
music12 chord find --midi 60,64,67 --strict           # 只留完全匹配
music12 chord find --midi 60,64,67,69 --root-location 0      # 指定根音区分 C6/Am7
music12 chord find --midi 60,61 --fallback pcset      # >7 音降级集合论身份
music12 chord transform --root 0 --formula dom7 --keys 0,4,10   # 键集 vs 公式 → omit/min/maj/p/dim/aug 六桶
music12 chord formulas --tags sus                     # 按标签过滤公式表（97 个）
music12 chord formulas --id dom7b9                    # 单条公式详情
```

输出 `pianoKeyIds`（按度数顺序）、`scoreSymbol`、`intervalList`、`cnName`；find 的每条读法带 `tier`（可信级别）、`cost`、`transform`（省略/添加说明）。

## scale —— 调式音阶

```bash
music12 scale create --root 0 --mode DORIAN           # 度→键映射 + 变音表
music12 scale degree-chord --root 0 --mode NATURAL_MAJOR --degree 5 --seventh  # G7
music12 scale all-chords --root 0 --mode NATURAL_MAJOR --seventh               # 1-7 级全量和弦
music12 scale find --keys 0,2,4,5,7,9,11              # 键集 → 全部调式读法（含拼写层）
music12 scale find --keys 0,1,3,5,6,8,10 --modes HARMONIC_MINOR
music12 scale notes-in --keys 0,4,7 --root 0 --mode NATURAL_MAJOR   # 是否全在调内
music12 scale notes-in-all --keys 0,4,7               # 这组音共同属于哪些调（带度数）
music12 scale degree-of --key 4 --root 0 --mode NATURAL_MAJOR      # E 是 3 度
music12 scale degree-in-all --key 4                   # 单音在所有调里的级数
music12 scale by-degrees --at 1=0,3=4,5=7             # 度数位置约束查调
music12 scale note-by-degree --root 0 --mode DORIAN --degree 3     # 度 → 键 + 拼写
music12 scale root-note --root 0 --mode DORIAN        # 主音拼写
music12 scale alter-sum --root 0 --mode HARMONIC_MINOR --step F    # 调内某音的升降总数
music12 scale mode-info --mode ALTERED                # 单调式元数据（forte/tags）
music12 scale modes --tags '中国'                     # 标签过滤 63 个调式
```

## keysig / fifth —— 调号与五度圈

```bash
music12 keysig note --step C --alter 1                # 该主音的调号（大小调并列）
music12 keysig alters 3                               # 3 个升号落在哪些音（F C G）；也可写 --num 3
music12 keysig scale -3                                # 3 个降号的大/小调主音；也可写 --alters -3
music12 keysig relative --step C --alter 0 --to minor # 关系小调
music12 keysig enharmonic --step C --alter 1          # 等音调（C# ↔ Db）
music12 keysig neighbors --step C --alter 0           # 属调 G / 下属调 F
music12 keysig distance --from-step C --to-step E     # 调号距离（上行 4 / 下行 8，和恒 12）
music12 fifth --position 0                            # 五度圈圈位详情
music12 fifth --alter 2 --move 1                      # 2 升号再走一步
```

理论调（|调号|≥8，如 9 个升号）按主音拼法查询永远安全返回完整记录；`circleId: -1` 是「无座位」哨兵，`fifth --alter 9` 这类要圈位的请求会显式报错并附等音建议。

## radix / constants —— 底层进制与常量表

```bash
music12 radix base7 --value 33                        # → 圈 4 位 5
music12 radix base12 --pair 1,1                       # → 13
music12 radix step --step E --octave 4                # → base10 30
music12 radix interval --num 9                        # → 1 八度 + 2 度
music12 constants                                     # 音名表 + 97 公式 + 63 调式 ID 清单
```

## 典型工作流

1. **给一组音找和弦**：`chord find --midi 60,64,67,69` → 等和弦并列（C6 / Am7）时用 `--root-location` 定根音裁决。
2. **判断某旋律能否配某和弦**：`scale notes-in --keys ... --root ... --mode ...` 一发 bool。
3. **找和声小调的属七**：`scale degree-chord --root 0 --mode HARMONIC_MINOR --degree 5 --seventh`。
4. **移调**：`note move --step F --alter 1 --octave 4 --move 5` → 新键位 + 双拼写自选。

## 约定

- 输入域：`find --midi` 收 MIDI 音高（60=C4 按表内 semitone 逻辑）；其余键位一律 0-11 的 pianoKeyId。
- 输出 JSON 的嵌套结构体（formula/mode/fifth 表行）用 Go 字段名（`Id` `CnName` `Forte` …），顶层对象用 camelCase。
- 少于 3 个不同音的 find 报错；>7 音返回空（`--fallback pcset` 降级）。
- 度数一律 1 起（1=主音）；`degreeAlterations` 里 -1 = 缺度（五声调式缺 4/7 度）。
