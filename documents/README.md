# music12 分章教程导读（`v6.0.0`）

本目录收录 `music12 v6.0.0` 的 10 篇循序渐进人类可读教程。所有代码示例均基于 `v6.0.0` 最新 API 实跑校验。

## 推荐阅读路线

| 章节 | 标题 | 核心内容 |
|---|---|---|
| **01** | [快速上手](./01-getting-started.md) | 安装、12 个子路径导入、`pianoKeyId (0–11)` 一等公民心智与三分钟上手 |
| **02** | [Radix（双进制数学根基）](./02-radix.md) | 7 进制（音名度数）与 12 进制（物理半音）如何协同解释等音、音程与五度圈 |
| **03** | [Note（音符）](./03-note.md) | `(step, alter, octave)`、逻辑八度与实际八度非负正模双射、等音异名、泛音列 |
| **04** | [Interval（音程）](./04-interval.md) | 纯音程链与大小音程链、等音程查询、度数与半音间距换算 |
| **05** | [Chord（和弦 · 三层架构）](./05-chord.md) | 18 原子功能骨架、`.ext()`/`.set()` 叠置、两级纯剥离、第三层 `ChordSpelling` 与 `parseChordSymbol` |
| **06** | [ChordFormula（和弦词典）](./06-chord-formula.md) | 97 条标准和弦图鉴、`(skeletonId, decorations)` 双射认亲与五维 `tags` 标签检索 |
| **07** | [Scale（调式 · 三层架构）](./07-scale.md) | 45 个唯一调式结构 × 63 张中西文化角色档案（含中国五声/七声偏音 `passing`）、第三层 `ScaleSpelling` 与顺阶和弦 |
| **08** | [Find（反向识别与输出投影）](./08-find.md) | `findChord` 原位/转位真值、`findNotesInChords` / 7 档 `findNotesInScales` 对偶反查、`scoreChroma` 打分与零胶水 `formatChordSymbol` / `simplifyChord` / `formatChordDegree` |
| **09** | [Factory（工厂函数）](./09-factory.md) | `getNote` / `getInterval` / `getChord` / `getScale` 直观音名构造入口 |
| **10** | [Advanced（五度圈与调号导航）](./10-advanced.md) | `CircleOfFifths` 圈位运算、调号升降序列与关系调/等音调/相邻调距离 |

## 延伸资料

- **AI 完整速查手册**：[`../AGENTS.md`](../AGENTS.md)
- **AI Agent 渐进式双擎 Skill & CLI**：[`../skills/music12/SKILL.md`](../skills/music12/SKILL.md)
- **三语言严格形式化规范（TS / Rust / Go 对拍基准）**：[`../spec/README.md`](../spec/README.md)
- **同类开源乐理库深度对比**：[`../comparisons/README.md`](../comparisons/README.md)
