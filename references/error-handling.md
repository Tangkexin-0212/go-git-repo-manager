# Error Handling & Timeout Control

本文件定义错误处理和超时控制的详细规范。

## 1. 错误处理原则

### 1.1 显式处理
所有 `error` 返回值必须被处理或向上传递：

```go
// 正确：向上传递
func CreateBranch(ctx context.Context, repoDir, name string) error {
    if err := validateBranchName(name); err != nil {
        return fmt.Errorf("validate branch name: %w", err)
    }
    // ...
}

// 错误：忽略
func CreateBranch(ctx context.Context, repoDir, name string) error {
    validateBranchName(name) // 忽略错误
    // ...
}
```

### 1.2 错误包装
使用 `%w` 动词包装错误，保留错误链：

```go
if err := cmd.Run(); err != nil {
    return fmt.Errorf("git command failed (args: %v): %w", args, err)
}
```

### 1.3 错误判断
优先使用 `errors.Is` / `errors.As`，不使用字符串匹配：

```go
// 退出码判断
var exitErr *exec.ExitError
if errors.As(err, &exitErr) {
    // git 命令执行但返回非零退出码
    return fmt.Errorf("git exited with code %d: %s",
        exitErr.ExitCode(), exitErr.Stderr)
}

// 超时判断
if errors.Is(err, context.DeadlineExceeded) {
    return fmt.Errorf("git command timed out: %w", err)
}
```

## 2. 超时控制规范

### 2.1 强制超时
所有 `os/exec` 调用必须使用 `context.WithTimeout`：

```go
func RunGit(ctx context.Context, repoDir string, timeout time.Duration, args ...string) ([]byte, error) {
    ctx, cancel := context.WithTimeout(ctx, timeout)
    defer cancel()

    fullArgs := append([]string{"-C", repoDir}, args...)
    cmd := exec.CommandContext(ctx, "git", fullArgs...)

    output, err := cmd.CombinedOutput()
    if err != nil {
        return nil, &GitError{
            Command: strings.Join(args, " "),
            Output:  string(output),
            Err:     err,
        }
    }
    return output, nil
}
```

### 2.2 超时时间分级
| 操作类型 | 超时 | 说明 |
|---------|------|------|
| `git status` | 10s | 本地只读 |
| `git log` | 10s | 本地只读 |
| `git diff` | 10s | 本地只读 |
| `git add` | 30s | 本地写 |
| `git commit` | 30s | 本地写 |
| `git checkout` | 30s | 本地写 |
| `git branch` | 30s | 本地写 |
| `git merge` | 60s | 本地写 |
| `git rebase` | 60s | 本地写 |
| `git push` | 120s | 远程 |
| `git pull` | 120s | 远程 |
| `git fetch` | 120s | 远程 |
| `git clone` | 600s | 远程大操作 |

### 2.3 超时处理
超时后必须清理资源：

```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()

cmd := exec.CommandContext(ctx, "git", "commit", "-m", message)
if err := cmd.Run(); err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        // 进程会被自动 kill
        return fmt.Errorf("git commit timed out after 30s: %w", err)
    }
    return fmt.Errorf("git commit failed: %w", err)
}
```

## 3. 自定义错误类型

### 3.1 GitError
```go
type GitError struct {
    Command string
    Args    []string
    Output  string
    Err     error
}

func (e *GitError) Error() string {
    return fmt.Sprintf("git %s failed: %v, output: %s",
        e.Command, e.Err, e.Output)
}

func (e *GitError) Unwrap() error {
    return e.Err
}
```

### 3.2 BranchError
```go
type BranchError struct {
    BranchName string
    Operation  string
    Err        error
}

func (e *BranchError) Error() string {
    return fmt.Sprintf("branch %s %s failed: %v",
        e.BranchName, e.Operation, e.Err)
}

func (e *BranchError) Unwrap() error {
    return e.Err
}
```

## 4. 输入验证

### 4.1 分支名验证
```go
func validateBranchName(name string) error {
    if name == "" {
        return errors.New("branch name is empty")
    }
    if len(name) > 50 {
        return fmt.Errorf("branch name too long: %d > 50", len(name))
    }
    // 禁止的字符
    invalidChars := []string{" ", "~", "^", ":", "?", "*", "[", "\\"}
    for _, ch := range invalidChars {
        if strings.Contains(name, ch) {
            return fmt.Errorf("branch name contains invalid char %q: %s", ch, name)
        }
    }
    return nil
}
```

### 4.2 提交信息验证
```go
func validateCommitMessage(msg string) error {
    if msg == "" {
        return errors.New("commit message is empty")
    }
    if len(msg) > 5000 {
        return fmt.Errorf("commit message too long: %d > 5000", len(msg))
    }
    return nil
}
```

## 5. 日志与可观测性

### 5.1 记录操作
```go
func RunGit(ctx context.Context, repoDir string, timeout time.Duration, args ...string) ([]byte, error) {
    start := time.Now()
    logger.Printf("git %s starting, timeout=%s", strings.Join(args, " "), timeout)

    output, err := runGitInternal(ctx, repoDir, timeout, args...)

    logger.Printf("git %s finished in %s, err=%v",
        strings.Join(args, " "), time.Since(start), err)
    return output, err
}
```

### 5.2 不泄露敏感信息
```go
// 错误：日志中暴露密钥
logger.Printf("git push https://user:token@github.com/...")

// 正确：脱敏
logger.Printf("git push origin")
```

## 6. 恢复与回滚

### 6.1 操作前记录
```go
func Commit(ctx context.Context, repoDir, message string) error {
    // 记录当前 HEAD
    headBefore, err := RunGit(ctx, repoDir, 10*time.Second, "rev-parse", "HEAD")
    if err != nil {
        return fmt.Errorf("get HEAD before commit: %w", err)
    }
    logger.Printf("HEAD before commit: %s", string(headBefore))

    // 执行 commit
    if err := runCommit(ctx, repoDir, message); err != nil {
        return err
    }

    // 记录新 HEAD
    headAfter, err := RunGit(ctx, repoDir, 10*time.Second, "rev-parse", "HEAD")
    if err != nil {
        return fmt.Errorf("get HEAD after commit: %w", err)
    }
    logger.Printf("HEAD after commit: %s", string(headAfter))

    return nil
}
```

### 6.2 回滚方案
所有写操作必须提供回滚方案：

```go
// 回滚 commit
func RevertCommit(ctx context.Context, repoDir, commitHash string) error {
    return RunGit(ctx, repoDir, 30*time.Second, "reset", "--hard", commitHash+"^")
}
```
