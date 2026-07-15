# pwsh 中文乱码修复计划

## 问题

opencode 通过 `-NoProfile` 启动 pwsh 执行命令，跳过用户 profile 中的 UTF-8 编码设置。
中文 Windows 默认输出编码为 CP936 (GBK)，但 opencode 按 UTF-8 解码 stdout，导致非 ASCII 字符乱码。

## 方案

用 Go 编写 `pwsh-wrapper.exe` 替代 `pwsh.exe` 作为 opencode 的 shell 配置。

```
opencode → pwsh-wrapper.exe → (Windows API 设 UTF-8) → pwsh.exe
                          ↖ exec.Command 直接透传参数，无 cmd 中介
```

## 文件

| 文件 | 动作 | 说明 |
|------|------|------|
| `pwsh-wrapper.go` | 新建 | Go 源码，~40 行 |
| `pwsh-wrapper.exe` | 编译产出 | 单文件 exe，~2MB |
| `~/.config/opencode/opencode.jsonc` | 新建/修改 | 配置 `"shell"` 指向包装器 |

## pwsh-wrapper.go 逻辑

1. `kernel32.SetConsoleOutputCP(65001)` — 控制台输出代码页切 UTF-8
2. `kernel32.SetConsoleCP(65001)` — 控制台输入代码页切 UTF-8
3. 环境变量追加 `PYTHONIOENCODING=utf-8` — 防止 Python 子进程回退 GBK
4. `exec.Command("pwsh.exe", os.Args[1:]...)` — 透传所有参数，无中介
5. 透传 stdin/stdout/stderr
6. 捕获退出码并 `os.Exit()` 透传

## 构建

```powershell
cd ~\.config\opencode
# 一次性编译
go build -ldflags="-s -w" -o pwsh-wrapper.exe pwsh-wrapper.go
```

## 配置

```jsonc
// ~/.config/opencode/opencode.jsonc
{
  "shell": "C:/Users/GAME/.config/opencode/pwsh-wrapper.exe"
}
```

## 验证

```powershell
# 所有命令在 opencode shell 模式下执行
Write-Output "你好世界"
ls 包含中文名的目录/
python -c "print('你好')"
Write-Output "Åé¼â"（故意传非 UTF-8 字节验证稳定性）
```

预期结果：全部正常显示，无 `ä½ å¥½` 等乱码。

## 回滚

删除或修改 `opencode.jsonc` 中 `shell` 配置即可恢复原状。
