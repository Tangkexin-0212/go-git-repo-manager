# Commit Workflow

## 1. 提交前检查

执行提交前必须完成以下只读检查：

```bash
# 查看当前状态
git status

# 查看暂存的变更
git diff --cached

# 查看未暂存的变更
git diff

# 查看最近提交以匹配风格
git log -n 10 --oneline
```

## 2. 暂存策略

### 精确暂存（推荐）
按文件或 hunk 暂存，避免 `git add -A` 误纳入敏感文件：

```bash
git add <file1> <file2>
git add -p  # 交互式选择 hunk
```

### 禁止暂存的文件
- `.env`、`*.key`、`*.pem`、`credentials.json`
- `vendor/`（除非项目策略要求）
- 大型二进制文件
- IDE 配置文件（`.idea/`、`.vscode/` 除非团队共享）

## 3. 提交信息规范

遵循 **Conventional Commits**：

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Type 清单
| Type | 用途 |
|------|------|
| `feat` | 新功能 |
| `fix` | Bug 修复 |
| `docs` | 文档变更 |
| `style` | 代码格式（不影响功能） |
| `refactor` | 重构（非新增功能、非修复 Bug） |
| `test` | 测试相关 |
| `chore` | 构建、依赖、配置等杂项 |
| `perf` | 性能优化 |
| `ci` | CI/CD 相关 |
| `build` | 构建系统或外部依赖变更 |

### 示例
```
feat(auth): add JWT token refresh logic

Implements automatic token refresh when expiry < 5 minutes.
Uses sync.Mutex to prevent concurrent refresh race conditions.

Closes #123
```

## 4. 提交原则

- **单一职责**：一个提交只做一件事，不混合功能和修复
- **原子性**：每个提交都能独立编译通过
- **可追溯**：提交信息说明"为什么"而非"做了什么"
- **大小适中**：单次提交不超过 500 行（建议值）

## 5. 执行流程

### Medium 流执行步骤

1. **展示暂存计划**：
   ```text
   即将暂存以下文件：
   - path/to/file1.go
   - path/to/file2.go
   即将执行：git add path/to/file1.go path/to/file2.go
   是否继续？
   ```

2. **展示提交计划**：
   ```text
   即将提交：
   提交信息：
   feat(auth): add JWT token refresh logic

   变更摘要：
   - 新增 token/refresh.go
   - 修改 middleware/auth.go

   即将执行：git commit -m "..."
   是否继续？
   ```

3. **执行并验证**：
   ```bash
   git commit -m "$(cat <<'EOF'
   feat(auth): add JWT token refresh logic

   Implements automatic token refresh when expiry < 5 minutes.
   EOF
   )"
   git log -n 1 --stat
   ```

## 6. Go 代码实现要点

通过 `os/exec` 调用 git 时：

```go
func Commit(ctx context.Context, repoDir, message string) error {
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()

    cmd := exec.CommandContext(ctx, "git", "-C", repoDir, "commit", "-m", message)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("git commit failed: %w, output: %s", err, output)
    }
    return nil
}
```

关键点：
- 使用 `context.WithTimeout` 设置超时
- 使用 `exec.CommandContext` 而非 `exec.Command`
- 使用 `CombinedOutput` 捕获 stdout + stderr
- 用 `fmt.Errorf("...: %w", err)` 包装错误
- 不使用 `panic`，通过 `error` 返回
