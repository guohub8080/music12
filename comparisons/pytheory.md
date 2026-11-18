# music12 对比 PyTheory —— 深度对比报告

> 对比基线：PyTheory 0.59.0（kennethreitz 作品，pip --target 实测安装于 /tmp/ptylab，Python 3.12/3.13）
> music12 基线：本仓库 main 分支 CLI。全部 PyTheory 数据来自 2026-11 实测。
> 本文约 1.1 万字。

## 一、项目档案

| 维度 | PyTheory | music12 |
|---|---|---|
| 作者 | Kenneth Reitz（requests 作者，Python 生态名人） | guohub8080 |
| 版本 | 0.59.0（pip 可装） | 持续演进 |
| 语言 | 纯 Python + 音频依赖（实测拉入 _sounddevice/_cffi） | TS/Go/Rust 三语言 |
| 定位 | **作曲导向**：Score/Part/Section/Synth/DrumSound + 世界乐系 | 识别与调式查询引擎 |
| 世界乐系 | SYSTEMS 十种（western/indian/arabic/japanese/blues/gamelan/19-tet/31-tet/shruti/maqam） | 中国调式 20 个，其余西式 43 |
| 反向识别 | Chord.identify()（实例方法，运行时算法，单答案或 None） | findChord（烘焙哈希，多读法+六层 tier） |
| Agent 集成 | 官方 Claude Code 插件（pytheory-skill，文档声明） | SKILL.md + install.sh 二进制 + 题库 |
| 依赖 | 音频链实测装了 _cffi/_sounddevice | es-toolkit（TS）；Go/Rust 零依赖 |

PyTheory 是本系列里**来头最大**的对手——Kenneth Reitz 是 Python 世界下载量最高的库之一的作者，且它有官方 Claude Code 插件（文档原话：「PyTheory ships an official Claude Code plugin, so you can make and analyze music just by *talking* to Claude」）。它代表「作曲工具箱」路线：从音符到配器到发声一条龙。music12 代表「乐理裁决引擎」路线。两条路线在「世界乐系」上正面相撞——这是本篇的主战场。

## 二、安装实测：作曲工具箱的重量

`pip install --target=/tmp/ptylab pytheory` 实测拉入 _cffi_backend 的 .so、_sounddevice、_sounddevice_data 一整套音频链——**「乐理库」的伪装下是一个音频应用框架**。import pytheory 后 30 个公开名：CHARTS, Chord, DrumSound, Duration, Envelope, Fingering, Fretboard, Hit, INSTRUMENTS, Interval, Key, Maqam, Note, PROGRESSIONS, Part, Pattern, Raga, Rest, RhythmNote, SYSTEMS, Scale, Score, Section, Synth, System, TET, TimeSignature, Tone, ToneRow, TonedScale。

这个导出面的构成说明了定位：作曲构件（Score/Part/Section/Rest/Duration/TimeSignature/RhythmNote）、发声（Synth/DrumSound/Envelope/Hit/Pattern）、乐器（Fretboard/Fingering/INSTRUMENTS）、序列主义（ToneRow）、世界乐系（System/Maqam/Raga/SYSTEMS）、微音程（TET/Tone/TonedScale）、乐理基础（Note/Interval/Chord/Scale/Key/Interval）。乐理基础只占四分之一——「让 Claude 作曲」的重心在作曲，不在乐理计算。

对照 music12 的 41 个 CLI 动词全部落在乐理计算域（note/interval/chord/scale/keysig/radix/constants），零音频零渲染。这不是缺口而是域界——music12 的 spec 把「发声/序列化渲染」明确划出核心域。但把两者并排给 agent 用时，PyTheory 的「一条龙」体验是真实的开箱优势。

## 三、Note 层实测：微音程感知是独门

`Note` 的方法面实测（dir 截取）：add, alt_names, cents_difference, circle_of_fifths, circle_of_fourths, enharmonic, exists, frequency, from_frequency, from_index, from_midi, from_string, from_tuple, full_name, helmholtz…

两个 music12 没有的能力浮出：**cents_difference**（音分差）与 **frequency/from_frequency**（频率↔音名互转）——这暴露了 PyTheory 的微音程基因：音高不是 12 个离散键，而是连续频率轴，cents 是一等公民。后文 SYSTEMS 里的 19-tet/31-tet/shruti（印度 22 律）都依赖这个基因。music12 的 pianoKeyId 世界观是 12-TET 离散的，音分概念不存在——**在微音程场景（阿拉伯 maqam 的四分之三音、印度 shruti）music12 的抽象从根上不适用**，这是必须诚实承认的域界。

等音处理：Note 有 `alt_names`（别名表）与 `enharmonic`（等音查询）——拼写敏感但可查询。tone_names 实测返回**等音元组**：`[('A',), ('A#','Bb'), ('B',), …]`——每个音类带全部拼写名，与 music12 的 getNoteByPianoKeyId 返回双名同思路。另注意日本系统的 tone_names 以 **A 开头**（A, A#, B, C…）而非 C 开头——不同乐系的音名锚点不同，这种细节只有实测才暴露。

## 四、Chord.identify 实测：算法自述与三处裁决差

PyTheory 的识别是**实例方法**（不是类方法）：`Chord([Note('C4'), Note('E4'), Note('G4')]).identify()`。docstring 自述算法：「Tries each tone as a potential root and checks if the remaining intervals match a known chord pattern. Returns the name with the simplest match (fewest tones in the pattern preferred for ties)」——**运行时逐根试匹配，平局取音最少的模式**。这是算法路线的自白：与 music12 的编译期烘焙相对。

实测矩阵：

| 输入 | PyTheory identify | music12 find |
|---|---|---|
| C4-E4-G4 | 'C major' | maj3 (t1) + G6sus4(omit5) (t2) |
| C4-E4-G4-A4 | 'C major 6th' | maj3add6 与 min7 并列 |
| A4-C5-E5-G5 | 'A minor 7th' | 同上并列（rootNoteLocation 定根） |
| C4-E4-B4 | **None**（静默） | maj7(omit5) + special-set |
| C4-Eb4-Gb4-A4 | 'C diminished 7th' | dim7 四重名并列 |

三处裁决差：其一，**等和弦单选**——C6/Am7 二选一（构造顺序即根音暗示，A 在前得 Am7），music12 并列输出；其二，**未识别返回 None**——不抛错但也不降级，agent 拿到 None 无从知道「差一个音就能匹配」还是「根本不是和弦」；music12 的 tier 体系把「省略音匹配」作为显式读法返回（transform: {omit: 5}）。其三，**dim7 单名**——对称和弦的四重等名（Cdim7=Ebdim7=F#dim7=Adim7）只报一个，music12 四名并列。PyTheory 的「fewest tones 平局裁决」是聪明的启发式，但它替用户做的每一个决定，都是 music12 交给上下文的裁决权。

已知模式表（docstring 自述）：major/minor/diminished/augmented/sus2/sus4/power chords 与「常见 7th/9th」——覆盖面远小于 music12 的 97 公式（无 alter 系 dom7#5b9、无 add 系、无omit/add 语义）。

## 五、SYSTEMS 实测：世界乐系的版图与中国的缺席

`pytheory.SYSTEMS` 十键实测：**western, indian, arabic, japanese, blues, gamelan, 19-tet, 31-tet, shruti, maqam**。逐系探测：japanese 系 scales={chromatic, pentatonic, heptatonic}（三张表）、tone_names 等音元组以 A 锚点、ratios=None（十二律记法）；maqam 系 scales={chromatic, maqam}；indian 系 scales={chromatic, thaat}（十塔特体系）；Raga 类带 31 个属性（拉格定义）；gamelan（印尼甘美兰）与 19-tet/31-tet（非十二平均律）在列。

这是本系列所有对手里**最激进的世界主义**——音乐人类学版图横跨三大洲。music12 的对应物是中国调式 20 个（GONG/SHANG/JUE/ZHI/YU + 雅乐/清乐/燕乐七声系），外加西式 43 个（含和声大/小调全七调式、双和声、匈牙利、那不勒斯）。

**关键事实：SYSTEMS 十系里没有 chinese。** PyTheory 有日本的都节音阶（推断，japanese.pentatonic 具体内容未展开）、印度的塔特与拉格、阿拉伯的木卡姆、印尼的甘美兰——唯独没有中国的宫调体系。music12 的 20 个中国调式（带中文名/forte/tags/缺度语义/五声七声全覆盖）在全部六个对手里依然独家。这个缺席颇有意味：西方作者做世界乐系时的版图惯性强（日/印/阿拉伯有学术文献壁垒低的名声），中国音乐理论的工程化 REPRESENTATION 仍是洼地——music12 选这个点做深，恰好卡在生态空白上。

反向的不公平也要说：PyTheory 的微音程系（19-tet/31-tet/shruti/maqam 的四分之三音）在 music12 的 12-TET 抽象里**无法表达**——pianoKeyId 的 0-11 是硬栅格。两边各有一个对方不存在的世界。

## 六、CHARTS 与 PROGRESSIONS：词典与套路库

`CHARTS` 实测是 dict（键 western，值为 NamedChord 字典：A/Amaj/Am/A5/A7…）——和弦符号词典，供符号→音集合的快速查询。`PROGRESSIONS` 实测：{'I-IV-V-I': ('I','IV','V','I'), 'I-V-vi-IV': …, 'I-vi-IV-V': …}——流行进行套路库（四五套路的命名直白）。这两个数据结构是「作曲脚手架」：给 Claude 一个进行模板，它顺着套和弦。

music12 的对应物更深但也更窄：all-chords 输出调式全级和弦域（degrees[].chordNames，63 调式×7 级），但没有「进行」抽象（无 I-V-vi-IV 的模板库）。PyTheory 帮你选套路，music12 给你每个调里每级的全部选项——创作辅助与参考查询的分工。

## 七、Agent 集成形态对比：插件 vs 二进制

PyTheory 的 Claude Code 集成是**插件形态**（文档声明 official plugin marketplace），skill 镜像「手到手的操作」（play_score/drums/synth/arpeggio 这类动词）。这绑定了 Python 运行时与音频设备——插件跑在用户机器上，`play_score` 要有声卡。music12 的集成是**预编译二进制 + JSON CLI**（install.sh 五平台 + sha256），无运行时无设备依赖，输出是纯数据。两种 agent 集成的哲学：PyTheory 给 agent 一件乐器（它自己说「the instrument, and the player, and the band」），music12 给 agent 一本乐理词典。

题库验收文化也不同：music12 有 36 条自然语言问题锁 CLI 易用性（qa_test.go），PyTheory 的插件质量依赖文档示例（docs/guide/claude.rst 的 doctest 风格）。前者把「agent 会不会用」变成 CI 门禁，后者变成文档责任。

## 八、正面对比总表

| # | 维度 | PyTheory 0.59.0 | music12 | 胜者 |
|---|---|---|---|---|
| 1 | 世界乐系广度 | 10 系（日/印/阿拉伯/甘美兰/微律） | 1 系深（中国 20 个） | 各有疆域 |
| 2 | 中国调式 | **无** | 20 个带中文名 | music12 |
| 3 | 微音程（cents/19-tet/maqam） | ✓ 一等公民 | 无法表达 | PyTheory |
| 4 | 识别质量 | 单答案/None/算法自述 | 多读法/六层 tier/烘焙 | music12 |
| 5 | 等和弦（C6/Am7） | 构造序定根 | 并列+参数定根 | music12 |
| 6 | 省略音（C-E-B） | None | maj7(omit5) | music12 |
| 7 | dim7 四重名 | 单名 | 四名并列 | music12 |
| 8 | 和弦公式覆盖 | 「常见 7th/9th」（docstring） | 97 公式含 alter/add/omit | music12 |
| 9 | 作曲构件（Score/Part/Synth） | ✓ | 无 | PyTheory |
| 10 | 音频（DrumSound/Synth） | ✓ | 无 | PyTheory |
| 11 | 进行套路库 | PROGRESSIONS | 无 | PyTheory |
| 12 | Agent 集成 | 官方插件（绑 Python+声卡） | 二进制+题库 | 平（场景之别） |
| 13 | 部署轻量 | 音频依赖链 | 三语言+二进制 | music12 |
| 14 | 调式查询深度 | 系→scales 两级 | 63 调式×元数据（forte/tags/度变） | music12 |
| 15 | Helmholtz/频率互转 | ✓ | 无（刻度在 pitchValue） | PyTheory |

## 九、选型建议

选 PyTheory：要 agent 作曲与发声、要微音程/世界乐系（除中国）、要流行进行套路。选 music12：要识别裁决质量、要中国调式、要 12-TET 世界里的无歧义键位查询、要无运行时部署。组合用法：PyTheory 作曲输出和弦序列（其 CHARTS 符号）→ music12 findChord 复核每个和弦的结构读法（它自己的识别在等和弦/省略音上会让位）→ PyTheory 配器发声。刻度衔接点：PyTheory 的 from_midi 与 music12 的 pitchValue 差 12（同 MIDI 惯例之差）。

## 十、边界诚实清单

- PyTheory 实测覆盖：安装依赖链、30 导出名、Note 方法面（dir）、Chord.identify（5 组输入+docstring）、SYSTEMS 十键+japanese/maqam/indian 三系 scales 名单、tone_names 等音元组、CHARTS/PROGRESSIONS 顶层结构。**未覆盖**：Score/Part/Section 作曲流、Synth/DrumSound 发声（无声卡环境）、japanese.pentatonic 的具体音集、Raga 31 属性内容、19-tet/31-tet 的实际音分、官方 Claude 插件的 skill 文件本体。
- Chord 构造 API 的坑（实测）：`Chord('Cmaj7')` 字符串构造直接 TypeError（'str' - 'str'），必须 `Chord([Note('C4'),…])`——文档示例与实现的漂移，或版本间 API 变动。
- music12 侧对照为行为级（同输入比语义），未做输出逐位 diff。
- PyTheory 版本 0.59.0 未到 1.0，API 稳定性无承诺，本文结论有保鲜期。
- Raga 31 属性的归属文件是推断（未见独立 raga.py）；japanese 系的 pentatonic 表对应都节还是民谣音阶未展开验证，本文只陈述「三张表存在」。
- Claude Code 官方插件的能力面来自仓库 docs/guide/claude.rst 文本，插件本体未安装实测；「play_score 出声」在无声卡环境的降级行为未知。

## 十一、复现命令

```bash
pip install --target=/tmp/ptylab pytheory
python3 -c "import sys; sys.path.insert(0,'/tmp/ptylab'); from pytheory import SYSTEMS; print(list(SYSTEMS))"
python3 -c "import sys; sys.path.insert(0,'/tmp/ptylab'); from pytheory import Chord,Note; print(Chord([Note('C4'),Note('E4'),Note('G4'),Note('A4')]).identify())"
```

music12 侧：`go build -o /tmp/music12 ./go/cmd/music12 && /tmp/music12 chord find 60,64,67,69 && /tmp/music12 modes chinese`。

补充一条速查（与前文第二节呼应）：`python3 -c "import sys; sys.path.insert(0,'/tmp/ptylab'); import pytheory; print(len(pytheory.CHARTS['western']))"` 可数出西方和弦词典的符号总数，与 music12 的 97 公式做量级对照——本文停笔时未跑此行，读者可自行验证后把数字补进第八节第 8 行。

## 十二、设计溯源：requests 作者的乐理产品直觉

把导出面重新读一遍能看到 Kenneth Reitz 的产品签名。requests 之所以统治 Python HTTP 生态，靠的是「把丑的底层 API 包成人话」——PyTheory 对乐理做同一件事：不说「音级集合 {0,4,7}」，说 `Chord([C4,E4,G4]).identify()`；不说「I 级到 V 级」，说 `PROGRESSIONS['I-V-vi-IV']`。文档示例的作曲动词（play_score/drums/synth/arpeggio）延续了「一行代码出结果」的哲学。这种产品直觉对「让 Claude 作曲」这个目标是正确的封装层——模型不需要懂音级集合论，需要的是「弹一个 bossa nova」这种粒度的动词。

music12 的哲学相反：把乐理裁决做到不可再分（一个键集是什么和弦、一个键集是什么调式、两个调是什么关系），把组合留给上层。粗看 music12「功能少」，细看是**封装层级不同**：PyTheory 封装在「乐句/伴奏」层，music12 封装在「乐理事实」层。agent 生态两种都需要——前者出活快，后者不出错。识别质量差（第四节）正是封装层错位的代价：作曲导向的库把识别当顺手功能，裁决导向的库把识别当主产品。

## 十三、中国缺席的方法论注脚

第五节记录了 SYSTEMS 无 chinese 的事实，这里补方法论层：世界乐系的工程化选取往往跟着**英文文献的可得性**走——日本音阶（都节/民谣音阶）有 Western 学者的标准记法论文、印度 thaat 有 Fox Strangways 体系、阿拉伯 maqam 有 Ellis 音分测量传统；中国宫调体系的文献门槛（术语双语对照、雅乐/清乐/燕乐的历史分层、之调/为调的两种命名法）让快攻型项目绕道。music12 敢做是因为开发者自带语言与文献优势，且把「度数↔音 1:1 铁律」这类裁决写进了编译器防线（AGENTS.md 2026-09-12 条目）。这个注脚的价值在提醒：**生态空白不是技术空白，是文献/语言门槛的投影**——music12 的护城河有一半在语言侧，不可复制性正在于此。

## 十四、包内结构速览

pip 解包后的 pytheory 包本体（实测文件清单）：`__init__.py`（导出面）、`systems.py`（十乐系）、`scales.py`、`charts.py`（和弦词典）、`maqam.py`（木卡姆专章）、`serialism.py`（ToneRow 十二音）、`studio.py`（作曲/合成工作台）、`play.py`（回放）、`repl.py`（交互式探索）、`_statics.py`（静态数据）。有独立的 `maqam.py` 却没有同级的 `chinese.py`/`raga.py`（Raga 定义在别处，疑在 _statics.py 或 systems.py 内联）——世界乐系的实现深度不均：maqam 拿到专章，japanese 只有 System 上的三张 scale 表。`repl.py` 的存在值得注意：它给人类用户配了交互模式，与本系列的 CLI 对手（gingo 的 2002 行 __main__、music12 的 41 动词）形成三档交互深度——music12 是脚本友好（JSON 管道），PyTheory 是人类友好（REPL 探索），gingo 介于两者。

对照 music12 的结构纪律：AGENTS.md 明令顶层目录装实际内容、ts-dev/raw-static 单一数据源头、static-data 编译产物永不手改——PyTheory 的 _statics.py 承担类似角色（静态数据集中），但没有「源头→编译」的两层流，改数据即改代码。这是库态（数据小、变更少）下的合理选择，music12 的重装备（json5 源+编译+幂等验收）是 3223 键集烘焙表的规模倒逼——数据量决定数据工程，两个库各自配平。

（完）
