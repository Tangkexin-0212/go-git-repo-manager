# Init Workflow

## 1. 用途

`git init` 在当前目录初始化一个新的本地 Git 仓库。

## 2. 命令形式

```bash
# 普通仓库（有工作区）
git init

# 裸仓库（无工作区，用作中央服务器仓库）
git init --bare
```

## 3. 执行流程（Medium 流）

1. **展示计划**：
   ```text
   即将在目录 /path/to/project 初始化 Git 仓库。
   仓库类型：普通仓库 / 裸仓库
   即将执行：git init [--bare]
   是否继续？
   ```

2. **执行并验证**：
   ```bash
   git init
   ls -la .git  # 验证 .git 目录已创建
   git status   # 确认仓库可用
   ```

## 4. Go 代码实现

```go
func (r *RepoManager) Init(ctx context.Context, bare bool) error {
    args := []string{"init"}
    if bare {
        args = append(args, "--bare")
    }
    _, err := r.runGit(ctx, TimeoutInit, args...)
    if err != nil {
        return fmt.Errorf("git init: %w", err)
    }
    return nil
}
```

## 5. 注意事项

- `git init` 不会创建 `.gitignore`，需要后续手动配置
- 初始化后建议立即配置 `user.name` 和 `user.email`
- 裸仓库没有工作区，不能在其中直接编辑文件
- 在已有仓库中执行 `git init` 是安全的，不会破坏现有数据
