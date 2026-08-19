// Package gitutil 提供基于 os/exec 的 Git 仓库管理工具。
//
// 设计原则：
//  1. 遵循 Uber Go Style Guide
//  2. 所有错误显式处理，禁止 panic
//  3. 所有外部命令必须设置 context 超时控制
//  4. 优先使用 errors.Is / errors.As 判断错误
package gitutil

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// 超时时间分级（基于操作类型）
const (
	TimeoutReadonly = 10 * time.Second  // status / log / diff
	TimeoutLocal    = 30 * time.Second  // commit / checkout / branch
	TimeoutMerge    = 60 * time.Second  // merge / rebase
	TimeoutRemote   = 120 * time.Second // push / pull / fetch
)

// GitError 封装 git 命令执行失败的上下文信息。
type GitError struct {
	Command string // 执行的 git 子命令（如 "commit"）
	Args    []string
	Output  string // 命令的 stdout + stderr
	Err     error  // 底层错误
}

// Error 实现 error 接口。
func (e *GitError) Error() string {
	return fmt.Sprintf("git %s failed: %v, output: %s",
		e.Command, e.Err, e.Output)
}

// Unwrap 支持 errors.Is / errors.As。
func (e *GitError) Unwrap() error {
	return e.Err
}

// BranchError 封装分支操作失败的上下文信息。
type BranchError struct {
	BranchName string
	Operation  string // "create" / "delete" / "checkout"
	Err        error
}

// Error 实现 error 接口。
func (e *BranchError) Error() string {
	return fmt.Sprintf("branch %q %s failed: %v",
		e.BranchName, e.Operation, e.Err)
}

// Unwrap 支持 errors.Is / errors.As。
func (e *BranchError) Unwrap() error {
	return e.Err
}

// Config 定义 RepoManager 的配置。
type Config struct {
	RepoDir string // git 仓库根目录
}

// RepoManager 提供线程安全的 Git 仓库管理操作。
//
// 所有方法都遵循：
//   - 接受 context.Context 作为第一个参数
//   - 返回 error 作为最后一个返回值
//   - 不使用 panic
//   - 所有 os/exec 调用设置超时
type RepoManager struct {
	cfg Config
}

// NewRepoManager 创建一个新的 RepoManager。
func NewRepoManager(cfg Config) *RepoManager {
	return &RepoManager{cfg: cfg}
}

// runGit 执行 git 命令，返回 CombinedOutput。
//
// 超时通过 context 控制，调用方传入的 timeout 会覆盖 ctx 的 deadline（取较短者）。
func (r *RepoManager) runGit(ctx context.Context, timeout time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	fullArgs := append([]string{"-C", r.cfg.RepoDir}, args...)
	cmd := exec.CommandContext(ctx, "git", fullArgs...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, &GitError{
			Command: args[0],
			Args:    args,
			Output:  string(output),
			Err:     err,
		}
	}
	return output, nil
}

// validateBranchName 校验分支名合法性。
func validateBranchName(name string) error {
	if name == "" {
		return errors.New("branch name is empty")
	}
	if len(name) > 50 {
		return fmt.Errorf("branch name too long: %d > 50", len(name))
	}

	// git 不允许的字符
	invalidChars := []string{" ", "~", "^", ":", "?", "*", "[", "\\"}
	for _, ch := range invalidChars {
		if strings.Contains(name, ch) {
			return fmt.Errorf("branch name contains invalid char %q: %s", ch, name)
		}
	}
	return nil
}

// validateCommitMessage 校验提交信息合法性。
func validateCommitMessage(msg string) error {
	if strings.TrimSpace(msg) == "" {
		return errors.New("commit message is empty")
	}
	if len(msg) > 5000 {
		return fmt.Errorf("commit message too long: %d > 5000", len(msg))
	}
	return nil
}

// Status 执行 git status，返回输出。
func (r *RepoManager) Status(ctx context.Context) ([]byte, error) {
	return r.runGit(ctx, TimeoutReadonly, "status", "--porcelain")
}

// Log 执行 git log，返回最近 n 条提交。
func (r *RepoManager) Log(ctx context.Context, n int) ([]byte, error) {
	if n <= 0 {
		return nil, errors.New("n must be positive")
	}
	return r.runGit(ctx, TimeoutReadonly, "log", "-n", fmt.Sprintf("%d", n), "--oneline")
}

// CurrentBranch 返回当前分支名。
func (r *RepoManager) CurrentBranch(ctx context.Context) (string, error) {
	output, err := r.runGit(ctx, TimeoutReadonly, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// Add 暂存指定文件。
func (r *RepoManager) Add(ctx context.Context, files ...string) error {
	if len(files) == 0 {
		return errors.New("no files to add")
	}
	_, err := r.runGit(ctx, TimeoutLocal, append([]string{"add"}, files...)...)
	return err
}

// Commit 创建一个提交。遵循 Conventional Commits 规范。
func (r *RepoManager) Commit(ctx context.Context, message string) error {
	if err := validateCommitMessage(message); err != nil {
		return fmt.Errorf("invalid commit message: %w", err)
	}

	// 执行 commit
	_, err := r.runGit(ctx, TimeoutLocal, "commit", "-m", message)
	if err != nil {
		return fmt.Errorf("create commit: %w", err)
	}
	return nil
}

// CreateBranch 从 baseBranch 创建并切换到新分支。
// 如果 baseBranch 为空，从 HEAD 创建。
func (r *RepoManager) CreateBranch(ctx context.Context, branchName, baseBranch string) error {
	if err := validateBranchName(branchName); err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "create",
			Err:        err,
		}
	}

	base := baseBranch
	if base == "" {
		base = "HEAD"
	}

	_, err := r.runGit(ctx, TimeoutLocal, "checkout", "-b", branchName, base)
	if err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "create",
			Err:        err,
		}
	}
	return nil
}

// Checkout 切换到指定分支。
func (r *RepoManager) Checkout(ctx context.Context, branchName string) error {
	if err := validateBranchName(branchName); err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "checkout",
			Err:        err,
		}
	}

	_, err := r.runGit(ctx, TimeoutLocal, "checkout", branchName)
	if err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "checkout",
			Err:        err,
		}
	}
	return nil
}

// DeleteBranch 删除分支。
// 如果 force 为 false，使用 -d（安全删除，仅删除已合并分支）。
// 如果 force 为 true，使用 -D（强制删除），必须由用户明确确认。
func (r *RepoManager) DeleteBranch(ctx context.Context, branchName string, force bool) error {
	if err := validateBranchName(branchName); err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "delete",
			Err:        err,
		}
	}

	flag := "-d"
	if force {
		flag = "-D"
	}

	_, err := r.runGit(ctx, TimeoutLocal, "branch", flag, branchName)
	if err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "delete",
			Err:        err,
		}
	}
	return nil
}

// Merge 将 sourceBranch 合并到当前分支。
// 如果 noFF 为 true，使用 --no-ff 保留合并历史。
func (r *RepoManager) Merge(ctx context.Context, sourceBranch string, noFF bool) error {
	if err := validateBranchName(sourceBranch); err != nil {
		return &BranchError{
			BranchName: sourceBranch,
			Operation:  "merge",
			Err:        err,
		}
	}

	args := []string{"merge"}
	if noFF {
		args = append(args, "--no-ff")
	}
	args = append(args, sourceBranch, "-m", fmt.Sprintf("merge: integrate %s", sourceBranch))

	_, err := r.runGit(ctx, TimeoutMerge, args...)
	if err != nil {
		return &BranchError{
			BranchName: sourceBranch,
			Operation:  "merge",
			Err:        err,
		}
	}
	return nil
}

// Push 推送当前分支到远程。
// 如果设置 upstream 为 true，添加 -u origin。
func (r *RepoManager) Push(ctx context.Context, branchName string, upstream bool) error {
	if err := validateBranchName(branchName); err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "push",
			Err:        err,
		}
	}

	args := []string{"push"}
	if upstream {
		args = append(args, "-u", "origin")
	}
	args = append(args, branchName)

	_, err := r.runGit(ctx, TimeoutRemote, args...)
	if err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "push",
			Err:        err,
		}
	}
	return nil
}

// Pull 拉取远程分支并 rebase 到本地。
func (r *RepoManager) Pull(ctx context.Context, remote, branch string) error {
	if remote == "" {
		remote = "origin"
	}
	if err := validateBranchName(branch); err != nil {
		return fmt.Errorf("invalid branch: %w", err)
	}

	_, err := r.runGit(ctx, TimeoutRemote, "pull", "--rebase", remote, branch)
	if err != nil {
		return fmt.Errorf("pull %s %s: %w", remote, branch, err)
	}
	return nil
}

// Tag 创建标签。
func (r *RepoManager) Tag(ctx context.Context, tagName, message string) error {
	if tagName == "" {
		return errors.New("tag name is empty")
	}

	args := []string{"tag", "-a", tagName, "-m", message}
	_, err := r.runGit(ctx, TimeoutLocal, args...)
	if err != nil {
		return fmt.Errorf("create tag %s: %w", tagName, err)
	}
	return nil
}
