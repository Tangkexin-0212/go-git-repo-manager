# Go Git Repo Manager

> Golang 架构师视角的 Git 仓库管理 Skill，为 AI 编程助手装备专业的代码提交、分支管理、合并等能力。

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

## 简介

`go-git-repo-manager` 是一个面向 AI 编程助手（Codex / Trae / Cursor 等）的 Skill，为 AI 装备一个"10 年经验 Golang 架构师"的角色能力，辅助管理代码仓库的日常 Git 操作。

核心理念：**安全第一、证据驱动、显式错误处理、超时控制**。

## 适用场景

- 需要规范化代码提交（遵循 Conventional Commits）
- 需要安全的分支管理与合并流程
- 需要约束 AI 不执行破坏性 Git 操作（`push --force`、`reset --hard`）
- 需要符合 Uber Go Style Guide 的 Git 命令封装代码
- 需要带超时控制和显式错误处理的 Git 工具库

## 核心特性

- **角色设定**：10 年 Golang 架构师，精通 `os/exec`、`context`、`errors` 标准库
- **Uber Go Style Guide**：严格遵循 Uber Go 风格规范
- **显式错误处理**：所有 `error` 必须处理，禁止 `_ = err`，禁止 `panic`
- **超时控制**：所有 `os/exec` 调用强制设置 `context.WithTimeout`
- **三流门禁**：Light（只读）/ Medium（本地写）/ Strong（远程/破坏性）分级控制
- **证据标注**：每个操作标注证据状态（`命令已执行` / `输出已验证` / `仍未闭环`）
- **100% Git 命令覆盖**：支持 24 个常用 Git 命令

## 安装方法

### 方式 1：克隆安装

```bash
git clone https://github.com/Tangkexin-0212/go-git-repo-manager.git
```

将克隆的目录放入你的 AI 编辑器的 skills 目录：

**Trae 编辑器**：
```
<项目根目录>/.trae/skills/go-git-repo-manager/
```

**Codex**：
```bash
# 用户级安装
mv go-git-repo-manager ~/.agents/skills/go-git-repo-manager
```

**Cursor**：
将 `SKILL.md` 内容转换为 `.cursor/rules/go-git-repo-manager.mdc`。

**Claude Code**：
将 `SKILL.md` 摘要写入项目根目录的 `CLAUDE.md`。

### 方式 2：作为 Go 库使用

```bash
go get github.com/Tangkexin-0212/go-git-repo-manager
```

## 目录结构

```
go-git-repo-manager/
├── SKILL.md                          # Skill 主入口（角色设定 + 核心规则 + 路由）
├── README.md                         # 本文档
├── .gitignore
├── references/                       # 工作流参考文档
│   ├── workflow.md                   # 主工作流路由（Light/Medium/Strong 流）
│   ├── commit-workflow.md            # 提交流程（Conventional Commits）
│   ├── branch-workflow.md            # 分支管理（命名规范 + 增删查改）
│   ├── merge-workflow.md             # 合并流程（merge/rebase/冲突/回滚）
│   ├── init-workflow.md              # 仓库初始化（init/clone）
│   ├── remote-workflow.md            # 远程仓库管理（remote）
│   ├── restore-workflow.md           # 文件恢复（restore）
│   ├── cherry-pick-workflow.md       # 摘取提交（cherry-pick）
│   ├── bisect-workflow.md            # 二分查找（bisect）
│   ├── go-conventions.md             # Uber Go Style Guide 规范
│   └── error-handling.md             # 错误处理与超时控制
└── examples/                         # 示例 Go 代码
    ├── git_helper.go                 # 核心工具库（RepoManager + GitError）
    └── git_helper_extended.go        # 扩展命令（init/clone/diff/switch/rebase/remote/fetch/reset/revert/restore/reflog/stash/cherry-pick/bisect）
```

## 使用方式

### 在 AI 编辑器中使用

在对话中说出以下触发词，Skill 会自动加载：

| 说什么 | 触发的工作流 |
|-------|------------|
| "提交代码" / "帮我 commit" | commit-workflow |
| "创建分支" / "新建 feature 分支" | branch-workflow |
| "合并分支" / "merge 到 main" | merge-workflow |
| "推送代码" / "push 到远程" | merge-workflow（Strong 流） |
| "初始化仓库" / "git init" | init-workflow |
| "克隆仓库" / "clone 这个项目" | init-workflow |
| "恢复文件" / "git restore" | restore-workflow |
| "摘取提交" / "cherry-pick" | cherry-pick-workflow |
| "二分查找 bug" / "git bisect" | bisect-workflow |
| "管理远程仓库" / "git remote" | remote-workflow |

### 作为 Go 库使用

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/Tangkexin-0212/go-git-repo-manager/examples"
)

func main() {
    mgr := gitutil.NewRepoManager(gitutil.Config{
        RepoDir: "/path/to/your/repo",
    })

    ctx := context.Background()

    // 1. 查看状态
    status, err := mgr.Status(ctx)
    if err != nil {
        log.Fatalf("status failed: %v", err)
    }
    fmt.Println("Status:", string(status))

    // 2. 暂存文件
    if err := mgr.Add(ctx, "main.go", "utils.go"); err != nil {
        log.Fatalf("add failed: %v", err)
    }

    // 3. 提交（遵循 Conventional Commits）
    if err := mgr.Commit(ctx, "feat(auth): add JWT validation"); err != nil {
        log.Fatalf("commit failed: %v", err)
    }

    // 4. 创建并切换分支
    if err := mgr.CreateBranch(ctx, "feature/api", "main"); err != nil {
        log.Fatalf("create branch failed: %v", err)
    }

    // 5. 推送到远程（带超时控制）
    pushCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
    defer cancel()
    if err := mgr.Push(pushCtx, "feature/api", true); err != nil {
        log.Fatalf("push failed: %v", err)
    }
}
```

## 三流门禁（Mode Gate）

| 流强度 | 场景 | 约束 |
|-------|------|------|
| **Light** | 只读分析（status/log/diff） | 直接执行，不修改仓库 |
| **Medium** | 本地写（commit/branch/checkout） | 展示命令清单，等待确认 |
| **Strong** | 远程/破坏性（push/merge/reset --hard） | 必须提供回滚方案，人工确认 |

## Git 命令覆盖

| 功能分类 | 命令 | Go 方法 | 状态 |
|---------|------|---------|:---:|
| 仓库管理 | `git init` | `Init()` | ✅ |
| | `git clone` | `Clone()` | ✅ |
| 基础操作 | `git add` | `Add()` | ✅ |
| | `git commit` | `Commit()` | ✅ |
| | `git status` | `Status()` | ✅ |
| | `git diff` | `Diff()` | ✅ |
| 分支管理 | `git branch` | `CreateBranch()` / `DeleteBranch()` | ✅ |
| | `git switch/checkout` | `Switch()` / `Checkout()` | ✅ |
| | `git merge` | `Merge()` | ✅ |
| | `git rebase` | `Rebase()` / `RebaseAbort()` / `RebaseContinue()` | ✅ |
| 远程协作 | `git remote` | `AddRemote()` / `RemoveRemote()` / `ListRemotes()` | ✅ |
| | `git push` | `Push()` | ✅ |
| | `git pull` | `Pull()` | ✅ |
| | `git fetch` | `Fetch()` | ✅ |
| 查看历史 | `git log` | `Log()` | ✅ |
| 撤销与恢复 | `git reset` | `Reset()` | ✅ |
| | `git revert` | `Revert()` | ✅ |
| | `git restore` | `Restore()` | ✅ |
| | `git reflog` | `Reflog()` | ✅ |
| 高级操作 | `git stash` | `Stash()` / `StashPop()` / `StashList()` | ✅ |
| | `git cherry-pick` | `CherryPick()` / `CherryPickAbort()` / `CherryPickContinue()` | ✅ |
| | `git tag` | `Tag()` | ✅ |
| | `git bisect` | `Bisect()` | ✅ |

**覆盖率：24/24 = 100%** ✅

## 代码规范

严格遵循 [Uber Go Style Guide](https://github.com/uber-go/guide):

- 显式处理所有错误，禁止 `_ = err`
- 禁止 `panic`，通过 `error` 返回值向上传递
- 所有外部命令调用设置 `context.WithTimeout`
- 使用 `fmt.Errorf("...: %w", err)` 包装错误
- 使用 `errors.Is` / `errors.As` 判断错误类型

## 超时分级

| 操作类型 | 超时 |
|---------|------|
| 本地只读（status/log/diff） | 10 秒 |
| 本地写（commit/checkout/branch） | 30 秒 |
| 本地合并（merge/rebase） | 60 秒 |
| 远程操作（push/pull/fetch） | 120 秒 |
| 大仓库克隆（clone） | 600 秒 |

## License

MIT
