# 架构总览

- Status: Draft

### MOD-01 m1
- Status: Active
- Paths: internal/m1/**
- Public: internal/m1/m.go
- Depends: MOD-02
- Interfaces:
- Covers: FR-001
- Core: false

### MOD-02 m2
- Status: Active
- Paths: internal/m2/**
- Public: internal/m2/m.go
- Depends: MOD-03, MOD-06
- Interfaces:
- Covers: FR-001
- Core: false

### MOD-03 m3
- Status: Active
- Paths: internal/m3/**
- Public: internal/m3/m.go
- Depends: 
- Interfaces:
- Covers: FR-001
- Core: false

### MOD-04 m4
- Status: Active
- Paths: internal/m4/**
- Public: internal/m4/m.go
- Depends: MOD-01
- Interfaces:
- Covers: FR-001
- Core: false

### MOD-05 m5
- Status: Active
- Paths: internal/m5/**
- Public: internal/m5/m.go
- Depends: MOD-01
- Interfaces:
- Covers: FR-001
- Core: false

### MOD-06 m6
- Status: Active
- Paths: internal/m6/**
- Public: internal/m6/m.go
- Depends: 
- Interfaces:
- Covers: FR-001
- Core: false
