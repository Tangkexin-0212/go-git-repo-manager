# Restore Workflow

## 1. 用途

`git restore` 恢复工作区或暂存区的文件。Git 2.23+ 推荐使用 `restore` 替代 `checkout` 的文件恢复功能。

## 2. 常用命令

```bash
# 恢复工作区文件（丢弃未暂存的修改）
git restore <file>

# 恢复暂存区文件（取消暂存，git restore --staged）
git restore --staged <file>

# 同时恢复工作区和暂存区
git restore --staged --worktree <file>

# 从指定提交恢复
git restore --source=<commit> <file>
```

## 3. 执行流程（Medium 流）

### 恢复工作区文件
1. **展示计划**：
   ```text
   即将恢复工作区文件：
   - 文件：path/to/file.go
   - 操作：丢弃未暂存的修改
   - ⚠️ 警告：此操作不可撤销

   即将执行：git restore path/to/file.go
   是否继续？
   ```

2. **执行并验证**：
   ```bash
   git restore path/to/file.go
   git status  # 验证
   ```

### 取消暂存
```bash
git restore --staged path/to/file.go
```

## 4. restore vs reset 对比

| 特性 | `git restore` | `git reset` |
|------|--------------|-------------|
| 适用对象 | 单个文件 | 文件或整个分支 |
| 移动 HEAD | 否 | 是（可选） |
| 影响暂存区 | 可选（--staged） | 是 |
| 影响工作区 | 可选（默认） | 可选（--hard） |
| 推荐场景 | 文件级恢复 | 分支级回退 |

## 5. Go 代码实现

```go
func (r *RepoManager) Restore(ctx context.Context, staged bool, files ...string) error {
    if len(files) == 0 {
        return errors.New("no files to restore")
    }

    args := []string{"restore"}
    if staged {
        args = append(args, "--staged")
    }
    args = append(args, files...)

    _, err := r.runGit(ctx, TimeoutLocal, args...)
    if err != nil {
        return fmt.Errorf("git restore: %w", err)
    }
    return nil
}
```

## 6. 注意事项

- `git restore <file>` 会**丢弃**工作区的未暂存修改，不可撤销
- `git restore --staged <file>` 仅取消暂存，不影响工作区内容
- 恢复前建议先用 `git diff` 确认将要丢弃的内容
- 如果不确定，先用 `git stash` 保存当前状态
