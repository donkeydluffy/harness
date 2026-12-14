# PRD
- Current-Release: 1

### NFR-001 显式规则
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P0
- Fitness: deps.05

### NFR-002 人工豁免
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P1
- Fitness: manual (依赖人工评审)

### NFR-003 隐式性能
- Status: Active
- Release: 1
- Type: Quantitative
- Priority: P1
- Measure: echo 1
- Threshold: <= 10

### NFR-004 隐式场景
- Status: Active
- Release: 1
- Type: Scenario
- Priority: P1

### NFR-005 未来版本豁免
- Status: Active
- Release: 2
- Type: Constraint
- Priority: P2

### NFR-006 已删除豁免
- Status: Removed
- Release: 1
- Type: Constraint
- Priority: P2

### NFR-007 已被取代豁免
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P2
- Replaced-By: FR-001

### FR-001 取代需求
- Status: Active
- Release: 1
- Priority: P1
- Replaces: NFR-007
