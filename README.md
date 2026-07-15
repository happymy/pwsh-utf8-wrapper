# pwsh-utf8-wrapper

> **临时修复** — opencode 官方有 [PR #31985](https://github.com/anomalyco/opencode/pull/31985) 尝试修复，但提交 `34cfa8601` 仅停留在 `v2-shell-utf8` 分支，**未合入 `dev`/`v2` 主线，也未在任何发布版本中生效**。在官方正式发版前此包装器不可废弃。

## 问题

opencode 通过 `-NoProfile` 启动 pwsh，跳过用户 profile 中的 UTF-8 设置。中文 Windows 默认输出代码页为 CP936 (GBK)，opencode 按 UTF-8 解码 stdout，导致非 ASCII 字符乱码。

例如 `Write-Output "你好世界"` 输出变成 `ä½ å¥½ ä¸ ç` 等乱码。

## 修复方式

`pwsh-wrapper.exe` 在启动 pwsh 前调用 `kernel32.SetConsoleOutputCP(65001)` 将控制台代码页改为 UTF-8，并设置 `PYTHONIOENCODING=utf-8` 防止 Python 子进程回退 GBK。

## 使用方式

### 前提

- Go 1.20+（仅构建时需要，运行不需要）
- opencode 已安装并可用

### 构建

```powershell
cd ~\.config\opencode
go build -ldflags="-s -w" -o pwsh-wrapper.exe pwsh-wrapper.go
```

如果源码不在 `~/.config/opencode/`，从项目复制过去：

```powershell
copy C:\path\to\pwsh-utf8-wrapper\pwsh-wrapper.go ~\.config\opencode\
cd ~\.config\opencode
go build -ldflags="-s -w" -o pwsh-wrapper.exe pwsh-wrapper.go
```

### 配置

创建或编辑 `~/.config/opencode/opencode.jsonc`：

```jsonc
{
  "shell": "C:/Users/GAME/.config/opencode/pwsh-wrapper.exe"
}
```

路径中正斜杠和反斜杠均可，建议用正斜杠避免转义问题。用户目录名按实际替换。

### 验证

重启 opencode session 后，在 shell 模式下执行以下命令确认无乱码：

```powershell
Write-Output "你好世界"
python -c "print('你好')"
```

全部正常输出即修复成功。

### 原理

```
opencode → pwsh-wrapper.exe → SetConsoleOutputCP(65001) → pwsh.exe (透传全部参数)
                           ↖ PYTHONIOENCODING=utf-8
```

包装器只额外做了两件事：设代码页、设环境变量。然后 `exec.Command` 透传所有命令行参数、stdin/stdout/stderr、退出码。没有任何 cmd.exe 中介，无额外子进程层级。

## 文件

| 文件 | 说明 |
|------|------|
| `pwsh-wrapper.go` | Go 源码，~30 行 |
| `plan/pwsh-utf8-fix-plan.md` | 原始实施计划 |

## 回滚

删除或修改 `~/.config/opencode/opencode.jsonc` 中 `"shell"` 行，恢复默认 `pwsh.exe`：

```jsonc
{
  // 删除或注释掉这行：
  // "shell": "C:/Users/GAME/.config/opencode/pwsh-wrapper.exe"
}
```

重启 opencode 即可恢复原状，不留任何残留。
