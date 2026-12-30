# music12 Go CLI 全量命令参考（46 域动词 + 7 顶层命令）

> 适用场景：单点快速命令行查询，或无 Node.js 的极简/裸机环境。若需多步循环、整曲和弦进行推导或跨对象纵向组合，请优先使用 `node scripts/eval.mjs`（见主 `SKILL.md` 与 `references/api.d.ts`）。

## 安装与全局约定

```bash
bash "<skill_dir>/scripts/install.sh"
music12 version  # -> 6.0.0
```

- 结构：`music12 <domain> <verb> [flags]`（参数与旗标顺序自由，支持负整数直接传参如 `music12 keysig scale -2`）。
- 输出：全部两空格缩进 JSON；错误输出到 stderr 且退出码为 `1`。

```text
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

---

## 1. `note` —— 音符换算

```bash
music12 note create --step C --alter 0 --octave 4      # C4 → pianoKeyId 0, pitchValue 48
music12 note create 'F#5'                              # 单 token 简写 → pianoKeyId 6, pitchValue 66
music12 note from-key --id 1                           # 黑键 1 的 C#/Db 双拼写
music12 note from-key --id 1 --complex                 # 含重升重降拼法
music12 note move --step C --octave 4 --move 3         # 半音移动 → 键 3 + 各拼写
music12 note move --step B --alter 1 --octave 4 --move -2
music12 note gap --base 0 --target 3                   # 上行键距 3
music12 note between --step1 C --step2 G               # 两音间音程（纯五度，semitoneDelta 7）
music12 note random --kind black --octaves 3,4         # 随机黑键，八度限 3 或 4
```

---

## 2. `interval` —— 音程计算

```bash
music12 interval create --type maj --num 3             # 大三度 → semitoneGap 4
music12 interval create --type p --num 12              # 纯十二度 → 1 八度 + 纯五度
music12 interval from-semitone --semitone 4            # 4 半音 → maj3 等候选列表
music12 interval from-semitone --semitone -3           # 下行 3 半音
music12 interval slide --type maj --move 1             # 大→增（2367 家族滑动）
music12 interval slide --type p --move -1              # 纯→减（145 家族滑动）
music12 interval degree --from C --to E                # 音级距离 → degree 3
music12 interval degree --from E --to C --descending   # 下行
music12 interval pure --num 5                          # 纯音程判定（1/4/5 度为 true）
```

---

## 3. `chord` —— 18 骨架和弦、拼写、解析、格式化、Chroma 与反向识别

```bash
# 第一/二层：18 原子功能骨架构建 + --ext / --set / --omit / --sus
music12 chord create --root 0 --skeleton dom7
music12 chord create --root 0 --skeleton dom7 --ext 13 --set '#11'
music12 chord create --root 0 --skeleton dom7 --set '#5,b9' --spellings
music12 chord create --root 2 --skeleton maj7 --omit 5
music12 chord create --root 7 --skeleton dom7 --sus 4

# 离散 3–7 音 O(1) 哈希识别（含 bassPianoKeyId / isRootPosition / isInversion）
music12 chord find --midi 60,64,67,70
music12 chord find --midi 60,64,67 --strict
music12 chord find --midi 60,64,67,69 --root 0
music12 chord find --midi 60,64,67,69 --only-root-position
music12 chord find --midi 60,61,62,63,64,65,66,67 --fallback pcset

# 四阶段符号解析（Pop/Jazz Unicode / Harte 25 shorthand / 97 规范 ID / N.C. / X）
music12 chord parse --symbol "Cmaj7#11/E"
music12 chord parse "F#:min7/C#"
music12 chord parse "N.C."

# 调号感知格式化 / Level 0–3 简化 / Roman & Nashville 级数
music12 chord format --symbol "Ebmaj7/G" --quality jazz --prefer flat
music12 chord format --root 6 --formula halfdim7 --key-tonic 7 --key-mode major --style ascii
music12 chord simplify --symbol "Cmaj13#11/E" --level 2
music12 chord degree --symbol "Dm7" --tonic 0 --mode major
music12 chord degree --symbol "F#m7b5" --tonic 0 --mode major --system nashville

# 第三层五线谱音名拼写（17 标准根 / 35 显式根）
music12 chord spellings --symbol "Fm"
music12 chord spellings --root 6 --skeleton dim7 --step F --alter 1 --octave 4

# 包含关系反查（单音默认去自身根音，多音默认保留；--scope skeletons|all）
music12 chord notes-in --keys C,E
music12 chord notes-in --keys 0 --scope skeletons --include-own-root

# 连续权重 / Chroma 打分（默认 standard51，支持 2 音 power5）
music12 chord chroma --chroma 1,0,0,0,1,0,0,1,0,1,0,0 --bass 1,0,0,0,0,0,0,0,0,0,0,0 --preset skeleton18 --top-k 3
music12 chord find-weighted --notes 60:1,64:1,67:1,62:0.1 --preset standard51 --top-k 3
music12 chord find-weighted --notes 60,67

# 键集差异诊断与 97 只读公式图鉴
music12 chord transform --root 0 --formula dom7 --keys 0,4,10
music12 chord formulas --tags sus
music12 chord formulas --id 'maj7#5'
```

---

## 4. `scale` —— 45 唯一调式结构 × 63 文化角色档案与三层拼写

```bash
# 第二层客观琴键调式
music12 scale create --root 0 --mode DORIAN
music12 scale create --root 2 --mode YA_YUE_YU --spellings

# 第三层五线谱拼写与调号统计
music12 scale spellings --root 1 --mode NATURAL_MAJOR
music12 scale spellings --root 1 --mode NATURAL_MAJOR --step C --alter 1

# 第一层 63 张文化与音级角色档案卡（tonic|characteristic|leading|pillar|normal|passing）
music12 scale profiles --mode DORIAN
music12 scale profiles --id QING_YUE_GONG

# 顺阶和弦
music12 scale degree-chord --root 0 --mode NATURAL_MAJOR --degree 5 --seventh
music12 scale all-chords --root 0 --mode NATURAL_MAJOR --seventh

# 键集 O(1) 哈希反查与 7 档 --scope 包含关系反查
music12 scale find --keys 0,2,4,5,7,9,11 --scope diatonic --spellings
music12 scale notes-in --keys C --scope majorMinor
music12 scale notes-in --keys C,E --scope majorMinor,pentatonic --limit 5
music12 scale notes-in --keys 0,2 --modes YA_YUE_YU

# 度数查询、度位约束反查与 45 结构元数据
music12 scale degree-of --key 4 --root 0 --mode NATURAL_MAJOR
music12 scale by-degrees --at 1=0,3=4,5=7 --scope diatonic
music12 scale note-by-degree --root 0 --mode DORIAN --degree 3
music12 scale mode-info --mode ALTERED
music12 scale modes --tags chinese
```

---

## 5. `keysig` / `fifth` / `radix` / `constants`

```bash
music12 keysig note --step C --alter 1
music12 keysig alters 3
music12 keysig scale -3
music12 keysig relative --step C --alter 0 --to minor
music12 keysig enharmonic --step C --alter 1
music12 keysig neighbors --step C --alter 0
music12 keysig distance --from-step C --to-step E
music12 fifth --position 0
music12 fifth --alter 2 --move 1
music12 radix base7 --value 33
music12 radix base12 --pair 1,1
music12 radix step --step E --octave 4
music12 radix interval --num 9
music12 constants
```
