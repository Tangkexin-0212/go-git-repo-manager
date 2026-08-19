# Cherry-Pick Workflow

## 1. 用途

`git cherry-pick` 将其他分支的一个或多个特定提交应用到当前分支。

## 2. 适用场景

- 从 feature 分支摘取单个修复到 main
- 跨分支同步特定改动，不合并整个分支
- 发布分支回填修复

## 3. 常用命令

```bash
# 摘取单个提交
git cherry-pick <commit-hash>

# 摘取多个提交
git cherry-pick <hash1> <hash2> <hash3>

# 摘取提交范围（不含 start）
git cherry-pick <start>..<end>

# 不自动提交（仅应用变更到工作区）
git cherry-pick --no-commit <commit-hash>

# 中止 cherry-pick
git cherry-pick --abort

# 解决冲突后继续
git cherry-pick --continue
```

## 4. 执行流程（Medium 流）

1. **展示计划**：
   ```text
   即将执行 cherry-pick：
   - 源提交：abc1234
   - 目标分支：main（当前分支）
   - 提交信息：fix: resolve null pointer in auth

   即将执行：git cherry-pick abc1234
   是否继续？
   ```

2. **执行并验证**：
   ```bash
   git cherry-pick abc1234
   git log -n 3 --oneline  # 验证新提交
   git status
   ```

## 5. 冲突处理

```bash
# 1. 识别冲突
git status

# 2. 解决冲突标记
# 编辑冲突文件，移除 <<<<<<< ======= >>>>>>>

# 3. 标记已解决
git add <resolved-files>

# 4. 继续 cherry-pick
git cherry-pick --continue

# 或中止
git cherry-pick --abort
```

## 6. Go 代码实现

```go
func (r *RepoManager) CherryPick(ctx context.Context, commitHash string) error {
    if err := validateCommitHash(commitHash); err != nil {
        return fmt.Errorf("invalid commit hash: %w", err)
    }
    _, err := r.runGit(ctx, TimeoutCherryPick, "cherry-pick", commitHash)
    if err != nil {
        return fmt.Errorf("git cherry-pick %s: %w", commitHash, err)
    }
    return nil
}
```

## 7. 注意事项

- cherry-pick 会生成**新的提交**，commit hash 与原始不同
- cherry-pick 可能产生冲突，需手动解决
- 避免对已 cherry-pick 过的提交重复 cherry-pick
- cherry-pick 保留了原作者信息（Author），但 Committer 会变为当前用户
- 如果摘取的提交依赖同分支的其他提交，可能需要一并摘取
