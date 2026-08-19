# Workflow Router

## 1. 意图识别

用户输入后，首先判断意图类型并选择对应工作流：

| 用户意图 | 工作流文档 | Mode Gate |
|---------|-----------|-----------|
| 查看 status / log / diff | 只读分析 | Light |
| 初始化仓库（init） | init-workflow.md | Medium |
| 克隆仓库（clone） | init-workflow.md | Medium |
| 提交代码（commit） | commit-workflow.md | Medium |
| 创建分支 | branch-workflow.md | Medium |
| 切换分支（switch/checkout） | branch-workflow.md | Medium |
| 删除分支 | branch-workflow.md | Medium |
| 合并分支 | merge-workflow.md | Strong |
| 变基（rebase） | merge-workflow.md | Strong |
| 推送（push） | merge-workflow.md | Strong |
| 拉取（pull/fetch） | merge-workflow.md | Strong |
| 管理远程仓库（remote） | remote-workflow.md | Medium |
| 标签（tag） | commit-workflow.md | Medium |
| 重置（reset） | merge-workflow.md | Strong |
| 撤销提交（revert） | merge-workflow.md | Medium |
| 恢复文件（restore） | restore-workflow.md | Medium |
| 查看操作历史（reflog） | merge-workflow.md | Light |
| 临时保存（stash） | branch-workflow.md | Medium |
| 摘取提交（cherry-pick） | cherry-pick-workflow.md | Medium |
| 二分查找（bisect） | bisect-workflow.md | Medium |

## 2. 执行顺序

所有写操作遵循以下固定顺序：

1. **只读分析**：`git status` → `git log -n 5` → `git diff`（如需）
2. **展示计划**：列出将要执行的命令、影响文件、潜在风险
3. **等待确认**：明确询问"是否执行？"
4. **执行操作**：用户确认后执行，带超时控制
5. **验证结果**：执行只读命令确认操作生效
6. **证据标注**：标注 `命令已执行` / `输出已验证` / `仍未闭环`

## 3. Mode Gate 触发条件

### Light 流
- 仅执行只读 git 命令
- 不修改工作区、暂存区、版本库
- 可直接执行，无需确认

### Medium 流
- 修改本地版本库（commit、checkout、branch、tag）
- 不影响远程仓库
- 必须展示命令清单和影响范围，等待确认

### Strong 流
- 影响远程仓库（push、pull、fetch）
- 或可能丢失数据（merge、rebase、reset --hard、clean）
- 必须提供：
  - 操作命令清单
  - 受影响文件列表
  - 回滚方案（`git reflog`、`git reset --hard ORIG_HEAD`）
  - 等待人工确认

## 4. 安全红线

以下操作**禁止自动执行**，必须用户明确逐项确认：

- `git push --force` / `git push -f`
- `git reset --hard`
- `git clean -fd`
- `git branch -D`（强制删除未合并分支）
- `git rebase` 已推送的分支
- 任何对 `main` / `master` 分支的直接推送

## 5. 证据收集

执行任何操作前后，必须收集以下证据：

```bash
# 操作前
git status
git log -n 5 --oneline
git branch -vv

# 操作后
git status
git log -n 5 --oneline
git reflog -n 10  # 用于回滚
```
