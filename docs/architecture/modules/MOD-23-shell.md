# MOD-23 shell 详细设计

- Status: Draft

## 职责

把项目配置中的一条命令字符串变成在指定目录运行的进程，屏蔽各平台 shell 的差异（ADR-033）。工具命令、冒烟与启动命令、性能测量命令、自定义命令规则都经这里运行。

## 接口

### IF-061 Command
- Module: MOD-23
- Covers: FR-061

```go
// IF-061
// Command 返回在 dir 中运行 cmd 的进程，标准输入、输出由调用方设置（AC-061-5）。
// 非 Windows 用 sh -c；Windows 上 PATH 中有 sh 时用 sh -c，否则用 cmd /C。工作目录通过进程的 Dir 设置，不拼接 cd。
func Command(ctx context.Context, dir, cmd string) *exec.Cmd
```

## 内部设计

- 选择 shell 的函数接收操作系统名与查找可执行文件的函数作为参数，测试中可以在任何平台上覆盖 Windows 的两条分支；Command 只是用 runtime.GOOS 与 exec.LookPath 调用它。
- Windows 上找 sh 每个进程只做一次，结果缓存。
