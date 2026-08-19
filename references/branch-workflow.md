# Branch Workflow

## 1. 分支命名规范

### 前缀约定
| 前缀 | 用途 | 示例 |
|------|------|------|
| `feature/` | 新功能开发 | `feature/user-auth` |
| `fix/` | Bug 修复 | `fix/login-redirect` |
| `hotfix/` | 紧急生产修复 | `hotfix/sql-injection` |
| `release/` | 发布准备 | `release/v1.2.0` |
| `chore/` | 构建/依赖/配置 | `chore/upgrade-go-1.22` |
| `docs/` | 文档变更 | `docs/api-reference` |
| `refactor/` | 重构 | `refactor/split-handler` |

### 命名规则
- 全小写
- 单词用 `-` 分隔
- 不包含中文、空格、特殊字符
- 长度不超过 50 字符

## 2. 创建分支

### 从当前分支创建
```bash
git checkout -b feature/new-api
```

### 从指定分支创建（推荐）
```bash
git checkout -b feature/new-api main
```

### 创建远程跟踪分支
```bash
git fetch origin
git checkout -b feature/new-api origin/main
```

## 3. 切换分支

### 普通切换
```bash
git checkout feature/new-api
```

### 切换前必须检查
```bash
git status  # 确认无未提交变更
```

如果有未提交变更：
- **选项 A**：暂存变更 `git stash`
- **选项 B**：提交变更后再切换
- **选项 C**：放弃变更 `git checkout -- .`（需用户明确确认）

## 4. 删除分支

### 安全删除（推荐）
```bash
git branch -d feature/old-api
```
`-d` 会检查分支是否已合并，未合并会拒绝。

### 强制删除（需用户明确确认）
```bash
git branch -D feature/old-api
```
**禁止自动执行**，必须用户明确逐项确认。

### 删除远程分支（Strong 流）
```bash
git push origin --delete feature/old-api
```
必须展示完整操作清单和影响说明。

## 5. 分支策略建议

### 主干开发（适合小团队）
- `main` 为发布分支
- 直接在 `main` 上开发或从 `main` 拉短期分支

### Git Flow（适合版本发布）
- `main` 生产分支
- `develop` 开发分支
- `feature/*` 功能分支
- `release/*` 发布分支
- `hotfix/*` 紧急修复分支

### GitHub Flow（适合持续部署）
- `main` 主分支
- `feature/*` 功能分支
- 通过 PR 合并到 `main`

## 6. Medium 流执行步骤

1. **展示分支计划**：
   ```text
   即将创建分支：
   - 基点：main
   - 新分支名：feature/user-auth
   - 即将执行：git checkout -b feature/user-auth main
   是否继续？
   ```

2. **执行并验证**：
   ```bash
   git checkout -b feature/user-auth main
   git branch -vv  # 验证当前分支
   ```

## 7. Go 代码实现要点

```go
func CreateBranch(ctx context.Context, repoDir, branchName, baseBranch string) error {
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()

    base := baseBranch
    if base == "" {
        base = "HEAD"
    }

    cmd := exec.CommandContext(ctx, "git", "-C", repoDir, "checkout", "-b", branchName, base)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("create branch %q from %q failed: %w, output: %s",
            branchName, base, err, output)
    }
    return nil
}
```
