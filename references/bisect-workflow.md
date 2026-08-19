# Bisect Workflow

## 1. 用途

`git bisect` 通过二分查找法定位引入 bug 的提交。

## 2. 工作原理

1. 标记一个"好"的提交（已知没有 bug）
2. 标记一个"坏"的提交（已知有 bug）
3. Git 自动切换到中间提交
4. 测试该提交，标记为 good 或 bad
5. 重复直到定位到引入 bug 的具体提交

## 3. 常用命令

```bash
# 启动 bisect
git bisect start

# 标记当前提交为坏（有 bug）
git bisect bad

# 标记指定提交为好（无 bug）
git bisect good <commit-hash>

# 跳过当前提交（无法测试时）
git bisect skip

# 查看剩余 bisect 信息
git bisect view

# 结束 bisect，回到原分支
git bisect reset
```

## 4. 执行流程（Medium 流）

### 完整 bisect 流程
```bash
# 1. 启动
git bisect start

# 2. 标记坏提交（通常是当前 HEAD）
git bisect bad

# 3. 标记好提交（已知的正常版本）
git bisect good v1.0.0
# 或
git bisect good abc1234

# 4. Git 自动切换到中间提交，测试后标记
git bisect good  # 如果当前提交无 bug
# 或
git bisect bad   # 如果当前提交有 bug

# 5. 重复步骤 4 直到 Git 报告 "first bad commit"

# 6. 结束 bisect
git bisect reset
```

### 自动化 bisect
```bash
# 提供测试脚本，自动 bisect
git bisect start HEAD v1.0.0
git bisect run ./test.sh
# Git 会自动执行测试并二分查找
```

## 5. Go 代码实现

```go
type BisectCommand string

const (
    BisectStart  BisectCommand = "start"
    BisectGood    BisectCommand = "good"
    BisectBad     BisectCommand = "bad"
    BisectReset   BisectCommand = "reset"
    BisectSkip    BisectCommand = "skip"
    BisectView    BisectCommand = "view"
)

func (r *RepoManager) Bisect(ctx context.Context, cmd BisectCommand, args ...string) ([]byte, error) {
    validCmds := map[BisectCommand]bool{
        BisectStart:  true,
        BisectGood:    true,
        BisectBad:     true,
        BisectReset:   true,
        BisectSkip:    true,
        BisectView:    true,
    }
    if !validCmds[cmd] {
        return nil, fmt.Errorf("invalid bisect command: %s", cmd)
    }

    fullArgs := append([]string{"bisect", string(cmd)}, args...)
    output, err := r.runGit(ctx, TimeoutBisect, fullArgs...)
    if err != nil {
        return nil, fmt.Errorf("git bisect %s: %w", cmd, err)
    }
    return output, nil
}
```

## 6. 注意事项

- bisect 会切换 HEAD，操作完成后必须执行 `git bisect reset` 回到原分支
- 如果中间提交无法编译或测试，使用 `git bisect skip` 跳过
- bisect 范围越大，需要的二分次数越多（n 次二分可覆盖 2^n 个提交）
- 建议使用 `git bisect run` 自动化，减少手动操作
- bisect 期间不要执行其他 git 写操作
