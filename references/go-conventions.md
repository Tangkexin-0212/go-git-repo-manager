# Go Conventions (Uber Go Style Guide)

本文件定义 Skill 产出 Go 代码时必须遵循的规范，基于 Uber Go Style Guide。

## 1. 错误处理

### 显式处理所有错误
```go
// 正确
file, err := os.Open(path)
if err != nil {
    return fmt.Errorf("open %s: %w", path, err)
}
defer file.Close()

// 错误：忽略错误
file, _ := os.Open(path)
```

### 错误包装
```go
// 使用 %w 保留错误链
if err := doSomething(); err != nil {
    return fmt.Errorf("doSomething failed: %w", err)
}
```

### 错误判断
```go
// 正确：使用 errors.Is
if errors.Is(err, os.ErrNotExist) {
    // handle not found
}

// 正确：使用 errors.As
var pathErr *fs.PathError
if errors.As(err, &pathErr) {
    // handle path error
}

// 错误：字符串匹配
if strings.Contains(err.Error(), "not found") {
    // 不要这样做
}
```

### 自定义错误类型
```go
type GitError struct {
    Command string
    Output  string
    Err     error
}

func (e *GitError) Error() string {
    return fmt.Sprintf("git %s failed: %v, output: %s", e.Command, e.Err, e.Output)
}

func (e *GitError) Unwrap() error {
    return e.Err
}
```

## 2. 禁止 panic

### 禁止在业务代码中使用 panic
```go
// 错误
func divide(a, b int) int {
    if b == 0 {
        panic("division by zero")
    }
    return a / b
}

// 正确
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

### 允许 panic 的场景（仅限）
- `init()` 函数中的不可恢复错误
- 程序启动时配置校验失败
- 不变量被破坏（仅用于开发阶段断言）

## 3. 超时控制

### 所有外部命令必须设置超时
```go
func runGitCommand(ctx context.Context, repoDir string, args ...string) ([]byte, error) {
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()

    fullArgs := append([]string{"-C", repoDir}, args...)
    cmd := exec.CommandContext(ctx, "git", fullArgs...)

    output, err := cmd.CombinedOutput()
    if err != nil {
        return nil, fmt.Errorf("git %s failed: %w, output: %s",
            strings.Join(args, " "), err, output)
    }
    return output, nil
}
```

### 超时时间建议
| 操作类型 | 建议超时 |
|---------|---------|
| 本地只读（status/log/diff） | 10 秒 |
| 本地写（commit/checkout/branch） | 30 秒 |
| 本地合并（merge/rebase） | 60 秒 |
| 远程操作（push/pull/fetch） | 120 秒 |
| 大仓库克隆（clone） | 600 秒 |

### context 传递
```go
// 正确：context 作为第一个参数
func Commit(ctx context.Context, repoDir, message string) error

// 错误：使用 context.Background()
func Commit(repoDir, message string) error {
    ctx := context.Background() // 不要这样做
}
```

## 4. 命名规范

### 包名
- 全小写，单数
- 不使用下划线或驼峰
- 示例：`gitutil`、`branchmgmt`

### 导出标识符
- 使用驼峰命名，首字母大写
- 示例：`CreateBranch`、`MergeBranch`

### 未导出标识符
- 首字母小写
- 示例：`runCommand`、`parseOutput`

### 接口命名
- 单方法接口使用 `-er` 后缀
- 示例：`Committer`、`BranchCreator`

## 5. 函数签名

### 参数顺序
```go
// 正确：context 在前，然后是配置，最后是数据
func Process(ctx context.Context, cfg Config, data []byte) error

// 错误
func Process(data []byte, cfg Config, ctx context.Context) error
```

### 返回值
- 优先返回 `error` 作为最后一个返回值
- 不使用 `panic` 替代 `error`
- 不使用哨兵错误值（如 `io.EOF`）除非必要

## 6. 资源管理

### 使用 defer 释放资源
```go
file, err := os.Open(path)
if err != nil {
    return err
}
defer file.Close()
```

### context 取消时释放资源
```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()

cmd := exec.CommandContext(ctx, "git", "status")
output, err := cmd.CombinedOutput()
```

## 7. 并发控制

### 使用 sync.Mutex 而非 channel（简单场景）
```go
var mu sync.Mutex

func (r *Repo) Commit(message string) error {
    mu.Lock()
    defer mu.Unlock()
    // ...
}
```

### 使用 context 实现超时取消
```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

select {
case <-ctx.Done():
    return ctx.Err()
case result := <-ch:
    return result
}
```

## 8. 测试规范

### 表驱动测试
```go
func TestCreateBranch(t *testing.T) {
    tests := []struct {
        name        string
        branchName  string
        baseBranch  string
        wantErr     bool
    }{
        {"valid branch", "feature/test", "main", false},
        {"empty name", "", "main", true},
        {"invalid chars", "feature/test branch", "main", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := CreateBranch(context.Background(), "/tmp/repo", tt.branchName, tt.baseBranch)
            if (err != nil) != tt.wantErr {
                t.Errorf("CreateBranch() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```
