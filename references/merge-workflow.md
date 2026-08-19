# Merge Workflow

## 1. 合并前检查清单（必须完成）

```bash
# 1. 确认当前分支状态
git status
git branch -vv

# 2. 确认目标分支最新
git fetch origin
git log origin/main -n 5 --oneline

# 3. 确认源分支已通过测试
go test ./...

# 4. 确认无冲突（预检）
git merge --no-commit --no-ff feature/user-auth
# 如果有冲突，立即 abort
git merge --abort
```

## 2. 合并策略

### Fast-forward 合并（默认）
```bash
git merge feature/user-auth
```
适合：源分支线性领先于目标分支

### No-fast-forward 合并（推荐用于功能分支）
```bash
git merge --no-ff feature/user-auth -m "merge: integrate user-auth feature"
```
适合：保留分支历史，明确标记功能集成点

### Squash 合并（适合短命分支）
```bash
git merge --squash feature/user-auth
git commit -m "feat(auth): add user authentication"
```
适合：将多次提交压缩为单个提交

## 3. 变基（Rebase）

### 交互式变基（整理提交历史）
```bash
git rebase -i main
```

### 变基前检查
- 确认分支**未被推送**或推送后无人基于此分支开发
- **已推送的分支禁止变基**（除非用户明确确认）

### 变基冲突处理
```bash
# 解决冲突后
git add <resolved-files>
git rebase --continue

# 放弃变基
git rebase --abort
```

## 4. 冲突处理流程

### 识别冲突
```bash
git status
# 查看冲突文件
git diff --name-only --diff-filter=U
```

### 解决冲突
1. 逐文件解决冲突标记（`<<<<<<<`、`=======`、`>>>>>>>`）
2. 使用 `git add` 标记已解决
3. 使用 `git commit` 或 `git merge --continue` 完成

### 放弃合并
```bash
git merge --abort
```

## 5. 远程操作（Strong 流）

### 推送
```bash
# 普通推送
git push origin feature/user-auth

# 设置上游
git push -u origin feature/user-auth
```

### 拉取
```bash
# 推荐使用 rebase 保持线性历史
git pull --rebase origin main
```

### 强制推送（禁止自动执行）
```bash
# 推荐使用 --force-with-lease 而非 --force
git push --force-with-lease origin feature/user-auth
```
**必须用户明确确认**，且不针对 `main` / `master`。

## 6. 回滚方案

### 撤销合并（未推送）
```bash
git reset --hard ORIG_HEAD
# 或
git revert -m 1 <merge-commit>
```

### 撤销合并（已推送）
```bash
# 使用 revert 保留历史
git revert -m 1 <merge-commit>
git push origin main
```

### 查看 reflog
```bash
git reflog -n 20
```

## 7. Strong 流执行步骤

1. **展示完整操作清单**：
   ```text
   即将执行合并操作：
   - 目标分支：main
   - 源分支：feature/user-auth
   - 合并策略：--no-ff
   - 受影响文件：5 个
   - 回滚方案：git reset --hard ORIG_HEAD

   预检结果：
   - 测试：通过
   - 冲突：无
   - 远程同步：已同步

   即将执行：
   git checkout main
   git merge --no-ff feature/user-auth -m "merge: integrate user-auth"

   是否继续？
   ```

2. **执行并验证**：
   ```bash
   git checkout main
   git merge --no-ff feature/user-auth -m "merge: integrate user-auth"
   git log -n 3 --oneline
   git status
   ```

3. **记录 reflog 以备回滚**：
   ```bash
   git reflog -n 5
   ```

## 8. Go 代码实现要点

```go
func MergeBranch(ctx context.Context, repoDir, sourceBranch, targetBranch string, noFF bool) error {
    ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
    defer cancel()

    // 切换到目标分支
    checkoutCmd := exec.CommandContext(ctx, "git", "-C", repoDir, "checkout", targetBranch)
    if output, err := checkoutCmd.CombinedOutput(); err != nil {
        return fmt.Errorf("checkout target %q failed: %w, output: %s",
            targetBranch, err, output)
    }

    // 执行合并
    args := []string{"-C", repoDir, "merge"}
    if noFF {
        args = append(args, "--no-ff")
    }
    args = append(args, sourceBranch, "-m", fmt.Sprintf("merge: integrate %s", sourceBranch))

    mergeCmd := exec.CommandContext(ctx, "git", args...)
    output, err := mergeCmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("merge %q into %q failed: %w, output: %s",
            sourceBranch, targetBranch, err, output)
    }
    return nil
}
```
