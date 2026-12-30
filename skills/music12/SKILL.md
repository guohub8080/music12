---
name: music12
description: 乐理计算引擎（v6.0.0）——18 骨架和弦构成/拼写/符号解析/格式化/简化/级数/Chroma 打分/反向识别、45 结构×63 档案调式音阶与拼写、音程/半音计算、调号/五度圈、音符换算的 JSON CLI。Trigger on any mention of chord construction, chord parsing, chord identification, chord simplification, roman numerals, chroma scoring, interval or semitone calculation, scale modes, scale profiles, key signatures, circle of fifths, music theory, piano key ids, harmonic analysis, transposition, 或中文的「和弦/音阶/调式/音程/半音/调号/五度圈/乐理/转调/和声分析/级数/拼写」, whenever the task needs exact music-theory computation instead of memorized guesses.
---

# music12 skill (v6.0.0)

一个以 **pianoKeyId（0–11）为一等公民**、采用**和弦与音阶镜像三层架构**的乐理引擎，通过单个纯标准库 Go 二进制以 JSON-over-CLI 暴露全部能力。

核心理念：音名有记谱歧义（C♯ 还是 D♭？），钢琴键编号客观唯一。底层计算以 `pianoKeyId` 进、五线谱拼写与文化档案信息在第三层输出。

## 安装（首次使用前执行一次）

分发一律用 GitHub Releases 的预编译二进制（darwin/linux/windows × amd64/arm64），无需 Go 工具链：

```bash
bash "$(dirname "$SKILL_PATH")/scripts/install.sh"
# 或直接:
# bash <(curl -fsSL https://raw.githubusercontent.com/guohub8080/music12/main/skills/music12/scripts/install.sh)
```

装到 `~/.local/bin`（可用 `MUSIC12_INSTALL_DIR` 覆盖），自动探测平台并校验 sha256。
安装后验证：`music12 version` 应输出 `6.0.0`（或对应发行版本号）。

## 命令总览

结构：`music12 <domain> <verb> [flags]`（或顶层快捷命令），全部输出两空格缩进 JSON；错误走 stderr + 退出码 1。

**参数顺序自由**：主输入走位置参数、修饰走旗标，两者可任意混排（解析器自动重排）：

```bash
music12 scale degree-chord 7 NATURAL_MAJOR 5 --seventh   # 旗标在位置参数后也生效
music12 keysig relative E --to major
music12 keysig scale -2                                  # 负数直接写（纯数字自动识别，不会被当旗标）
music12 keysig scale --alters=-2                         # 旗标等号形式也支持负值
```

```
note     create from-key move gap between random
interval create from-semitone slide degree pure
chord    create find parse format simplify degree spellings
         notes-in chroma find-weighted transform formulas
scale    create spellings profiles degree-chord all-chords
         find notes-in degree-of by-degrees note-by-degree
         mode-info modes
keysig   note alters scale relative enharmonic neighbors distance
radix    base7 base12 step interval
顶层快捷  find find-scale formulas modes fifth constants version
```

共 **46 个域动词 + 7 个顶层快捷/命令**。

## note —— 音符换算

```bash
music12 note create --step C --alter 0 --octave 4      # C4 → pianoKeyId 0, pitchValue 48
music12 note create 'F#5'                              # 单 token 简写 → pianoKeyId 6, pitchValue 66
music12 note from-key --id 1                           # 黑键 1 的 C#/Db 双拼写
music12 note from-key --id 1 --complex                 # 连双升双降拼法一起给
music12 note move --step C --octave 4 --move 3         # 半音移动 → 键 3 + 各拼写
music12 note move --step B --alter 1 --octave 4 --move -2  # B#4 下行 2 半音
music12 note gap --base 0 --target 3                   # 上行键距 3
music12 note between --step1 C --step2 G               # 两音间音程（纯五度，semitoneDelta 7）
music12 note random --kind black --octaves 3,4         # 随机黑键，八度限 3 或 4
```

`--alter`：0=还原 1=升 -1=降。`--kind`：normal（默认，常用 17 拼法）white black casual（全 35 拼法）；`--complex` 含复杂拼法。`pitchValue` 按逻辑八度约定（**C5 = 60**）。

## interval —— 音程计算

```bash
music12 interval create --type maj --num 3             # 大三度 → semitoneGap 4
music12 interval create --type p --num 12              # 纯十二度 → 1 八度 + 纯五度
music12 interval from-semitone --semitone 4            # 4 半音 → maj3（候选列表）
music12 interval from-semitone --semitone -3           # 下行 3 半音
music12 interval slide --type maj --move 1             # 大→增（2367 家族滑动）
music12 interval slide --type p --move -1              # 纯→减（145 家族滑动）
music12 interval degree --from C --to E                # 音级距离 → degree 3
music12 interval degree --from E --to C --descending   # 下行
music12 interval pure --num 5                          # 纯音程判定（1/4/5 度为 true）
```

## chord —— 18 骨架和弦、拼写、解析、格式化、Chroma 与反向识别

```bash
# 1. 第一/二层：严格从 18 个原子功能骨架构建（--skeleton），叠置 --ext / --set / --omit / --sus
music12 chord create --root 0 --skeleton dom7
music12 chord create --root 0 --skeleton dom7 --ext 13 --set '#11'
music12 chord create --root 0 --skeleton dom7 --set '#5,b9' --spellings
music12 chord create --root 2 --skeleton maj7 --omit 5
music12 chord create --root 7 --skeleton dom7 --sus 4

# 2. 离散 3–7 音 O(1) 哈希识别（含客观 bassPianoKeyId / isRootPosition / isInversion）
music12 chord find --midi 60,64,67,70
music12 chord find --midi 60,64,67 --strict
music12 chord find --midi 60,64,67,69 --root 0                 # 指定根音区分 maj6 / min7
music12 chord find --midi 60,64,67,69 --only-root-position     # 仅保留原位读法（root == bass）
music12 chord find --midi 60,61,62,63,64,65,66,67 --fallback pcset  # >7 音降级集合论身份

# 3. 四阶段符号解析（Pop/Jazz Unicode / Harte 25 shorthand / 97 规范 ID / 哨兵）
music12 chord parse --symbol "Cmaj7#11/E"
music12 chord parse "F#:min7/C#"
music12 chord parse "N.C."

# 4. 输出层零胶水直通：调号感知格式化 / Level 0–3 简化 / Roman & Nashville 级数
music12 chord format --symbol "Ebmaj7/G" --quality jazz --prefer flat
music12 chord format --root 6 --formula halfdim7 --key-tonic 7 --key-mode major --style ascii
music12 chord simplify --symbol "Cmaj13#11/E" --level 2
music12 chord degree --symbol "Dm7" --tonic 0 --mode major
music12 chord degree --symbol "F#m7b5" --tonic 0 --mode major --system nashville

# 5. 第三层五线谱七进制音名拼写（17 标准根 / 35 显式根，|alter| >= 3 显式报错附等音建议）
music12 chord spellings --symbol "Fm"
music12 chord spellings --root 6 --skeleton dim7 --step F --alter 1 --octave 4

# 6. 包含关系反查（单音默认自动排除自身根音，多音默认保留；--scope skeletons|all）
music12 chord notes-in --keys C,E
music12 chord notes-in --keys 0 --scope skeletons --include-own-root

# 7. 连续权重 / Chroma 打分引擎（5 档预设默认 standard51，原生支持 2 音 power5）
music12 chord chroma --chroma 1,0,0,0,1,0,0,1,0,1,0,0 --bass 1,0,0,0,0,0,0,0,0,0,0,0 --preset skeleton18 --top-k 3
music12 chord find-weighted --notes 60:1,64:1,67:1,62:0.1 --preset standard51 --top-k 3
music12 chord find-weighted --notes 60,67

# 8. 键集差异诊断与 97 只读公式图鉴
music12 chord transform --root 0 --formula dom7 --keys 0,4,10
music12 chord formulas --tags sus
music12 chord formulas --id 'maj7#5'
```

18 原子骨架：`maj3` `min3` `dim3` `aug3` `sus2` `sus4` `maj6` `min6` `maj7` `dom7` `min7` `halfdim7` `dim7` `minmaj7` `dom7sus2` `dom7sus4` `maj7sus2` `maj7sus4`。`chord create` 返回 `skeletonId`、`triadSkeletonId`、`matchedFormulaId`、`scoreSymbol`、`pianoKeyIds`、`keyMask`、`degreeToPianoKeyId`、`decorations` 等字段。

## scale —— 45 唯一调式结构 × 63 文化角色档案与三层拼写

```bash
# 1. 第二层客观琴键调式（兼容 45 结构 ID、63 档案 ID 与上下行别名）
music12 scale create --root 0 --mode DORIAN
music12 scale create --root 2 --mode YA_YUE_YU --spellings

# 2. 第三层五线谱拼写与调号统计（21 候选 isNormal 优先 / 35 显式根）
music12 scale spellings --root 1 --mode NATURAL_MAJOR
music12 scale spellings --root 1 --mode NATURAL_MAJOR --step C --alter 1

# 3. 第一层 63 张文化与音级角色档案卡（role: tonic|characteristic|leading|pillar|normal|passing）
music12 scale profiles --mode DORIAN
music12 scale profiles --id QING_YUE_GONG

# 4. 顺阶和弦（按该级音向上递增合成 MIDI，原位读法排首）
music12 scale degree-chord --root 0 --mode NATURAL_MAJOR --degree 5 --seventh
music12 scale all-chords --root 0 --mode NATURAL_MAJOR --seventh

# 5. 键集 O(1) 哈希反查（126 键集 / 540 唯一读法，支持 --scope 与 --spellings）
music12 scale find --keys 0,2,4,5,7,9,11 --scope diatonic --spellings
music12 scale find --keys 0,1,3,5,6,8,10 --modes NATURAL_MAJOR

# 6. 包含关系反查（7 档冷热 --scope：major|minor|majorMinor|diatonic|western|pentatonic|all，支持逗号并集）
music12 scale notes-in --keys C --scope majorMinor
music12 scale notes-in --keys C,E --scope majorMinor,pentatonic --limit 5
music12 scale notes-in --keys 0,2 --modes YA_YUE_YU

# 7. 度数查询、度位约束反查与 45 结构元数据
music12 scale degree-of --key 4 --root 0 --mode NATURAL_MAJOR
music12 scale by-degrees --at 1=0,3=4,5=7 --scope diatonic
music12 scale note-by-degree --root 0 --mode DORIAN --degree 3
music12 scale mode-info --mode ALTERED
music12 scale modes --tags chinese
```

## keysig / fifth —— 调号与五度圈

```bash
music12 keysig note --step C --alter 1                # 该主音的调号（大小调并列）
music12 keysig alters 3                               # 3 个升号落在哪些音（F C G）；也可写 --num 3
music12 keysig scale -3                               # 3 个降号的大/小调主音；也可写 --alters -3
music12 keysig relative --step C --alter 0 --to minor # 关系小调
music12 keysig enharmonic --step C --alter 1          # 等音调（C# ↔ Db）
music12 keysig neighbors --step C --alter 0           # 属调 G / 下属调 F
music12 keysig distance --from-step C --to-step E     # 调号距离（上行 4 / 下行 8，和恒 12）
music12 fifth --position 0                            # 五度圈圈位详情
music12 fifth --alter 2 --move 1                      # 2 升号再走一步
```

理论调（`|调号| >= 8`，如 9 个升号）按主音拼法查询永远安全返回完整记录；`circleId: -1` 是「无座位」哨兵，`fifth --alter 9` 这类要圈位的请求会显式报错并附等音建议。

## radix / constants —— 底层进制与常量表

```bash
music12 radix base7 --value 33                        # → 圈 4 位 5
music12 radix base12 --pair 1,1                       # → 13
music12 radix step --step E --octave 4                # → base10 30
music12 radix interval --num 9                        # → 1 八度 + 2 度
music12 constants                                     # 7 音名 + 18 骨架 + 97 公式 + 45 调式结构 + 63 调式档案清单
music12 version                                       # 输出 CLI 版本号（6.0.0）
```

## 典型工作流

1. **给一组音找和弦并输出标准记谱**：`chord find --midi 60,64,67,69`（等和弦并列：`maj6` 原位、`min7` 转位；加 `--only-root-position` 或 `--root 0` 锁定原位/根音）→ `chord format` / `chord degree`。
2. **解析外部乐谱并简化伴奏**：`chord parse "Cmaj13#11/E"` → `chord simplify --symbol "Cmaj13#11/E" --level 2`（退回 18 功能骨架）或 `--level 3`（退回 6 三音根基）。
3. **查某组旋律音落在哪些常用调式或和弦**：`scale notes-in --keys C,E --scope majorMinor,pentatonic` / `chord notes-in --keys C,E`。
4. **区分同音集的中西调式角色**：`scale profiles --mode DORIAN` 对比西乐 `DORIAN`（6 级 `characteristic`）与中国 `YA_YUE_YU` / `QING_YUE_SHANG` / `YAN_YUE_ZHI`（二变偏音 `passing` + `tendencyTo`）。
5. **识别强力和弦或带噪声 MIDI 窗口**：`chord find-weighted --notes 60,67` 或 `chord chroma --chroma ...`。

## 约定

- 输入域：`chord find --midi` 与 `chord find-weighted --notes` 收整数 MIDI 音高（统一非负正模 `((x % 12) + 12) % 12`，兼容负 MIDI 与不同八度基准）；`chord notes-in` / `scale notes-in` 收 `0–11` 或 12 单字母位置符号 `C P D Q E F X G Y A Z B`；其余键位一律 `0–11` 的 `pianoKeyId`。
- 输出 JSON 的嵌套 Go 结构体（`formula` / `profile` / `spelling` / `fifth` 行）沿用 Go 导出字段名或 JSON tag，顶层响应对象用 camelCase。
- 少于 3 个不同音高类的 `chord find` 报错；`> 7` 音返回空（`--fallback pcset` 降级）；2 音强力和弦与 8+ 音带噪窗口用 `chord find-weighted`。
- 度数一律 1 起（1 = 主音/根音）；`scale mode-info` 中 `degreeSemitones` 的 `-1` 表示五声/六声缺度（`degreeAlterations` 缺度槽置 `0`）。
