# 07 · 调号与五度圈规范（KeySignature / CircleOfFifths）

## 1. 职责边界（用户裁决）

调号域只管调号本身：关系调 / 等音调 / 相邻调 / 调号距离。**不存在临时记号概念**；
「调内某音要不要升降」不是本域问题（拼写见 spec/05 §4 与 spec/06 §5）。

## 2. 调号函数族（typescript/KeySignature/methods/）

| 函数 | 行为 |
|---|---|
| getStaveAlterByNote(step, alter) | 音的主音调号数（如 F 大调 → -1） |
| getScaleByStaveAlters(staveAlter) | 调号数 → 对应大调音阶信息 |
| getAlterStepListByNum(num) | 调号数 → 升降音名列表（如 2♯ → [F, C]） |
| getRelativeMinor(step, alter) → I_KeyTonic | 关系小调 |
| getRelativeMajor(step, alter) → I_KeyTonic | 关系大调 |
| getEnharmonicKey(step, alter) → I_KeyTonic | 等音调（如 C♯ ↔ D♭） |
| getNeighborKeys(config) | 五度圈相邻调 |
| getKeySignatureDistance(config) | 两调号距离 |

I_KeyTonic 为主音结构（step + alter）。

## 3. 五度圈（typescript/CircleOfFifths/）

### 3.1 CircleOfFifths 类

基于 Base12Radix 的圈位模型；FIFTH_META 数据来自 static-data/fifth.json（编译自
ts-dev/raw-static/fifth.json5）。

### 3.2 哨兵值规则（历史 bug 教训，normative）

- fifth.json 中**理论调**（|调号| ≥ 8，如 D♯ 大调 9♯）的 circleID = **-1**，
  这是「无座位」标记，**不是合法圈位**。
- 消费端遇到哨兵值**必须**显式抛错并附等音建议（getFifthCircleByAlter 现行为：
  抛 CircleOfFifthsError，附 alter - 12×sign(alter) 的等音实用调号）。
- **禁止**把哨兵值喂给 CircleOfFifths/Base12Radix——取模后变成 11（F 位）静默返回
  错误数据（历史事故：用户问 9♯ 得到 F 大调）。

### 3.3 两层责任原则

数据表经 ts-dev/verify/verifyScales.ts（12354 项乐理对拍）与规则断言验证后即为可信；
此后用户端拿到错误结果，**应**优先怀疑消费代码消化了哨兵值/边界值，**禁止**先改数据
（fifth.json 数据从未错过，bug 全在代码层）。

### 3.4 理论调完整裁决仍在表里

按主音拼法查询（rawNoteStep + rawNoteAlter + mode）永远安全，返回完整记录含
actualNote* 等音替换结果；只有「要圈位座位」这一诉求才触发抛错。

## 4. 不变量

1. |调号| ≤ 7 的调**必须**有合法圈位（0–11）。
2. getEnharmonicKey 结果**必须**与源调同键集（pianoKeyId 相同）。
3. 相对大小调**必须**相差三个半音且调号相同。
