---
id: spec-005-v60-scale-three-layer-architecture
status: IN_PROGRESS
owner: planner-spec005
base_commit: "3149066"
platforms_required:
  - any
writable_paths:
  - spec/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

<一句话，可验证>

### 明确不做（Non-goals）

- <明确排除的范围>

### 验收门禁

- `go vet ./... && go test -count=1 ./...` → rc=0
- `go run ./cmd/exdevai check` → rc=0
- `go run ./cmd/exdevai scope handoffs/active/<id>.md` → rc=0

### 决策边界

- 若发现 `spec/README.md` 内部矛盾或需改白名单外文件，立即停手置 `status: BLOCKED` 并在下方 `RECEIPT` 写明等裁决。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`<sha>`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any |  |  |  | PENDING |

- **写锁自检**：`exdevai scope` → `rc=?`
- **待裁决 / 阻塞项**：
- **建议上游同步的规则或 Spec 变更**：
