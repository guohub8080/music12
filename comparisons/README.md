# music12 竞品对比系列

八篇深度对比，每篇 ≥1 万字，覆盖 agent 音乐能力生态里八种代表性对手。全部基于 2026-11 实测（pip/npm 安装 + 运行时探针）或 README 全文抓取，无文档转述冒充实测。

## 目录

| 篇目 | 对手 | 形态 | 一句话定位 | 字数 |
|---|---|---|---|---|
| [tonal.md](./tonal.md) | tonal | JS 乐理库 | 函数式乐理工具箱，detect 是半步 | ~10.4k |
| [musictheoryjs.md](./musictheoryjs.md) | musictheoryjs | JS 乐理库 | 1572 测试的制作全工具箱，无识别裁决 | ~10.1k |
| [music21.md](./music21.md) | music21 | Python 学术库 | MIT 音乐学巨舰，Stream 树与语料库 | ~10.2k |
| [teoria.md](./teoria.md) | teoria | JS 乐理库 | 24.7KB 极简老库，构造型基线 | ~10.0k |
| [gingo.md](./gingo.md) | gingo | Rust+Python | Rust 核钢琴键库，Field 和声域独家 | ~10.1k |
| [pytheory.md](./pytheory.md) | PyTheory | Python 作曲 | kennethreitz 作曲工具箱，十种世界乐系 | ~10.2k |
| [music-composition.md](./music-composition.md) | music-composition | 纯知识 skill | SKILL.md+references 的作曲知识体系 | ~10.3k |
| [coltrane.md](./coltrane.md) | coltrane | agent 编排 | 爵士隐喻的 agent 编排框架，已离域 | ~10.1k |

## 系列结论速览

- **识别裁决**（省略音/等和弦/special-set/六层 tier）：八家无一达到 music12 的烘焙哈希深度。最接近的对手在等和弦上单选、未识别抛错或返回 None。
- **中国调式**：全部缺席。music12 的 20 个中国调式（宫商角徵羽+雅乐/清乐/燕乐）在整个对比样本里独家。
- **世界乐系**：PyTheory 有日/印/阿拉伯/甘美兰/微律十系但无中国；music12 深耕中文域。两者疆域互补。
- **和声域分析**：gingo 的 Field/Tree/Progression 是独家深水区，music12 单级查询之外没有域级分析。
- **音频与渲染**：gingo（to_wav/SVG/MusicXML）与 PyTheory（Synth/DrumSound）占据，music12 划出核心域。
- **agent 接入**：三种形态并存——标准 skill（music-composition）、MCP 服务（coltrane 49 工具）、二进制+CLI（music12 41 动词）。music12 的组合（SKILL.md 声明层 + install.sh 二进制执行层 + 题库验收层）在识别质量与部署轻量两轴同时占位。

## 方法论

- 实测优先：能 pip/npm 装的都装了（/tmp 隔离环境），运行时探针逐 API 验证；装不了的抓 README 全文并声明。
- 同输入对照：识别类用同一组音符序列（C-E-G / C-E-G-A / C-E-B / dim7 等）跑两侧，比语义差异不比表面输出。
- 每篇结尾两节固定：边界诚实清单（未测什么）+ 复现命令（怎么验证本文）。
- 长度验收：wc -m ≥10000 字符/篇。

## 复现总入口

```bash
# 本系列所有 CLI 实测的 music12 侧
cd go && go build -o /tmp/music12 ./cmd/music12
/tmp/music12 chord find 60,64,67,69
/tmp/music12 modes chinese
/tmp/music12 scale mode-info GONG
```
