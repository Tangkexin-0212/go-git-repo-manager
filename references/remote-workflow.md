# Remote Workflow

## 1. 用途

`git remote` 管理本地仓库关联的远程仓库。

## 2. 常用命令

```bash
# 查看远程仓库地址
git remote -v

# 添加远程仓库
git remote add origin <url>

# 修改远程仓库地址
git remote set-url origin <new-url>

# 重命名远程仓库
git remote rename origin upstream

# 移除远程仓库
git remote remove origin
```

## 3. 执行流程

### 查看远程仓库（Light 流）
```bash
git remote -v
```

### 添加远程仓库（Medium 流）
1. **展示计划**：
   ```text
   即将添加远程仓库：
   - 名称：origin
   - URL：https://github.com/user/repo.git
   即将执行：git remote add origin <url>
   是否继续？
   ```

2. **执行并验证**：
   ```bash
   git remote add origin https://github.com/user/repo.git
   git remote -v  # 验证
   ```

### 移除远程仓库（Medium 流）
```bash
git remote remove origin
```

## 4. URL 格式验证

支持的 URL 协议：
- `https://` — HTTPS 协议
- `http://` — HTTP 协议（不推荐）
- `git@` — SSH 协议（如 `git@github.com:user/repo.git`）
- `ssh://` — SSH 协议

## 5. Go 代码实现

```go
func (r *RepoManager) AddRemote(ctx context.Context, name, url string) error {
    if err := validateRemoteName(name); err != nil {
        return fmt.Errorf("invalid remote name: %w", err)
    }
    if err := validateURL(url); err != nil {
        return fmt.Errorf("invalid remote url: %w", err)
    }
    _, err := r.runGit(ctx, TimeoutLocal, "remote", "add", name, url)
    if err != nil {
        return fmt.Errorf("git remote add %s: %w", name, err)
    }
    return nil
}
```

## 6. 注意事项

- 常见远程仓库命名约定：`origin`（主仓库）、`upstream`（上游仓库）
- 移除远程仓库不会删除远程仓库本身，仅解除本地关联
- 添加远程仓库后，首次推送需使用 `git push -u origin <branch>` 建立跟踪关系
