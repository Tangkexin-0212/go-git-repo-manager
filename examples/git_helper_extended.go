// 本文件补充 git_helper.go 中未实现的 Git 命令方法。
//
// 涵盖：init / clone / diff / switch / rebase / remote / fetch / reset / revert / restore / reflog / stash / cherry-pick / bisect
//
// 设计原则与 git_helper.go 一致：
//  1. 遵循 Uber Go Style Guide
//  2. 显式处理所有错误，禁止 panic
//  3. 所有 os/exec 调用通过 runGit 设置 context 超时
//  4. 输入参数校验在前
package gitutil

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// 额外超时常量
const (
	TimeoutInit       = 30 * time.Second  // git init
	TimeoutClone      = 600 * time.Second // git clone（大操作）
	TimeoutStash      = 30 * time.Second  // git stash
	TimeoutCherryPick = 30 * time.Second  // git cherry-pick
	TimeoutBisect     = 30 * time.Second  // git bisect
)

// ResetMode 定义 git reset 的模式。
type ResetMode string

const (
	// ResetSoft 仅移动 HEAD，不改动暂存区和工作区。
	ResetSoft ResetMode = "--soft"
	// ResetMixed 移动 HEAD 并重置暂存区，不改动工作区（默认）。
	ResetMixed ResetMode = "--mixed"
	// ResetHard 移动 HEAD 并重置暂存区和工作区。危险：丢弃未提交变更。
	ResetHard ResetMode = "--hard"
)

// validateRemoteName 校验远程仓库名合法性。
func validateRemoteName(name string) error {
	if name == "" {
		return errors.New("remote name is empty")
	}
	if len(name) > 50 {
		return fmt.Errorf("remote name too long: %d > 50", len(name))
	}
	invalidChars := []string{" ", "~", "^", ":", "?", "*", "[", "\\"}
	for _, ch := range invalidChars {
		if strings.Contains(name, ch) {
			return fmt.Errorf("remote name contains invalid char %q: %s", ch, name)
		}
	}
	return nil
}

// validateCommitHash 校验提交哈希合法性。
func validateCommitHash(hash string) error {
	if hash == "" {
		return errors.New("commit hash is empty")
	}
	if len(hash) < 7 {
		return fmt.Errorf("commit hash too short: %d < 7", len(hash))
	}
	for _, ch := range hash {
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
			return fmt.Errorf("commit hash contains invalid char %q: %s", ch, hash)
		}
	}
	return nil
}

// validateURL 校验远程 URL 基本合法性。
func validateURL(url string) error {
	if url == "" {
		return errors.New("url is empty")
	}
	if !strings.HasPrefix(url, "http://") &&
		!strings.HasPrefix(url, "https://") &&
		!strings.HasPrefix(url, "git@") &&
		!strings.HasPrefix(url, "ssh://") {
		return fmt.Errorf("unsupported url scheme: %s", url)
	}
	return nil
}

// ==================== 仓库管理 ====================

// Init 在指定目录初始化一个新的 Git 仓库。
// 如果 bare 为 true，创建裸仓库（无工作区）。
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

// Clone 克隆远程仓库到本地目录。
// repoURL 必须是合法的 Git URL（http/https/ssh）。
// targetDir 为空时使用仓库默认名称。
// 注意：clone 操作不依赖 RepoManager.cfg.RepoDir，直接在当前工作目录执行。
func (r *RepoManager) Clone(ctx context.Context, repoURL, targetDir string) error {
	if err := validateURL(repoURL); err != nil {
		return fmt.Errorf("invalid repo url: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, TimeoutClone)
	defer cancel()

	args := []string{"clone", repoURL}
	if targetDir != "" {
		args = append(args, targetDir)
	}

	cmd := exec.CommandContext(ctx, "git", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git clone %s: %w, output: %s", repoURL, err, output)
	}
	return nil
}

// ==================== 基础操作 ====================

// Diff 返回差异内容。
// 如果 staged 为 true，查看暂存区与上次提交的差异（git diff --staged）。
// 否则查看工作区与暂存区的差异。
func (r *RepoManager) Diff(ctx context.Context, staged bool) ([]byte, error) {
	args := []string{"diff"}
	if staged {
		args = append(args, "--staged")
	}
	output, err := r.runGit(ctx, TimeoutReadonly, args...)
	if err != nil {
		return nil, fmt.Errorf("git diff: %w", err)
	}
	return output, nil
}

// ==================== 分支管理 ====================

// Switch 切换分支。Git 2.23+ 推荐使用 switch 替代 checkout。
// 如果 create 为 true，创建并切换到新分支。
func (r *RepoManager) Switch(ctx context.Context, branchName string, create bool) error {
	if err := validateBranchName(branchName); err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "switch",
			Err:        err,
		}
	}

	args := []string{"switch"}
	if create {
		args = append(args, "-c")
	}
	args = append(args, branchName)

	_, err := r.runGit(ctx, TimeoutLocal, args...)
	if err != nil {
		return &BranchError{
			BranchName: branchName,
			Operation:  "switch",
			Err:        err,
		}
	}
	return nil
}

// Rebase 将当前分支变基到指定分支上。
// 注意：已推送的分支禁止变基，除非用户明确确认。
func (r *RepoManager) Rebase(ctx context.Context, ontoBranch string) error {
	if err := validateBranchName(ontoBranch); err != nil {
		return &BranchError{
			BranchName: ontoBranch,
			Operation:  "rebase",
			Err:        err,
		}
	}

	_, err := r.runGit(ctx, TimeoutMerge, "rebase", ontoBranch)
	if err != nil {
		return &BranchError{
			BranchName: ontoBranch,
			Operation:  "rebase",
			Err:        err,
		}
	}
	return nil
}

// RebaseAbort 中止当前变基操作。
func (r *RepoManager) RebaseAbort(ctx context.Context) error {
	_, err := r.runGit(ctx, TimeoutMerge, "rebase", "--abort")
	if err != nil {
		return fmt.Errorf("git rebase --abort: %w", err)
	}
	return nil
}

// RebaseContinue 解决冲突后继续变基。
func (r *RepoManager) RebaseContinue(ctx context.Context) error {
	_, err := r.runGit(ctx, TimeoutMerge, "rebase", "--continue")
	if err != nil {
		return fmt.Errorf("git rebase --continue: %w", err)
	}
	return nil
}

// ==================== 远程协作 ====================

// AddRemote 添加远程仓库关联。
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

// RemoveRemote 移除远程仓库关联。
func (r *RepoManager) RemoveRemote(ctx context.Context, name string) error {
	if err := validateRemoteName(name); err != nil {
		return fmt.Errorf("invalid remote name: %w", err)
	}

	_, err := r.runGit(ctx, TimeoutLocal, "remote", "remove", name)
	if err != nil {
		return fmt.Errorf("git remote remove %s: %w", name, err)
	}
	return nil
}

// ListRemotes 列出所有远程仓库。
func (r *RepoManager) ListRemotes(ctx context.Context) ([]byte, error) {
	output, err := r.runGit(ctx, TimeoutReadonly, "remote", "-v")
	if err != nil {
		return nil, fmt.Errorf("git remote -v: %w", err)
	}
	return output, nil
}

// Fetch 从远程仓库下载最新更新，但不自动合并。
// 如果 remote 为空，默认为 origin。
func (r *RepoManager) Fetch(ctx context.Context, remote string) error {
	if remote == "" {
		remote = "origin"
	}
	if err := validateRemoteName(remote); err != nil {
		return fmt.Errorf("invalid remote name: %w", err)
	}

	_, err := r.runGit(ctx, TimeoutRemote, "fetch", remote)
	if err != nil {
		return fmt.Errorf("git fetch %s: %w", remote, err)
	}
	return nil
}

// ==================== 撤销与恢复 ====================

// Reset 执行 git reset 操作。
//
// 危险：ResetHard 会丢弃工作区未提交的变更，必须由用户明确确认。
// target 为空时默认 HEAD。
func (r *RepoManager) Reset(ctx context.Context, mode ResetMode, target string) error {
	if mode != ResetSoft && mode != ResetMixed && mode != ResetHard {
		return fmt.Errorf("invalid reset mode: %s", mode)
	}
	if target == "" {
		target = "HEAD"
	}

	_, err := r.runGit(ctx, TimeoutLocal, "reset", string(mode), target)
	if err != nil {
		return fmt.Errorf("git reset %s %s: %w", mode, target, err)
	}
	return nil
}

// Revert 通过创建一个新提交来反向撤销指定提交。
// 相比 reset 更安全，不会丢失历史。
func (r *RepoManager) Revert(ctx context.Context, commitHash string) error {
	if err := validateCommitHash(commitHash); err != nil {
		return fmt.Errorf("invalid commit hash: %w", err)
	}

	_, err := r.runGit(ctx, TimeoutLocal, "revert", "--no-edit", commitHash)
	if err != nil {
		return fmt.Errorf("git revert %s: %w", commitHash, err)
	}
	return nil
}

// Restore 恢复工作区或暂存区的文件。
// 如果 staged 为 true，同时恢复暂存区文件（git restore --staged）。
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

// Reflog 查看所有 HEAD 的历史操作记录，用于找回丢失的提交。
// n 为返回的记录条数，n <= 0 时返回全部。
func (r *RepoManager) Reflog(ctx context.Context, n int) ([]byte, error) {
	args := []string{"reflog"}
	if n > 0 {
		args = append(args, fmt.Sprintf("-n%d", n))
	}

	output, err := r.runGit(ctx, TimeoutReadonly, args...)
	if err != nil {
		return nil, fmt.Errorf("git reflog: %w", err)
	}
	return output, nil
}

// ==================== 高级操作 ====================

// Stash 临时保存当前工作区的更改。
func (r *RepoManager) Stash(ctx context.Context) error {
	_, err := r.runGit(ctx, TimeoutStash, "stash", "push", "-m", "auto-stash")
	if err != nil {
		return fmt.Errorf("git stash: %w", err)
	}
	return nil
}

// StashPop 恢复并删除最近的 stash。
func (r *RepoManager) StashPop(ctx context.Context) error {
	_, err := r.runGit(ctx, TimeoutStash, "stash", "pop")
	if err != nil {
		return fmt.Errorf("git stash pop: %w", err)
	}
	return nil
}

// StashList 列出所有 stash。
func (r *RepoManager) StashList(ctx context.Context) ([]byte, error) {
	output, err := r.runGit(ctx, TimeoutReadonly, "stash", "list")
	if err != nil {
		return nil, fmt.Errorf("git stash list: %w", err)
	}
	return output, nil
}

// CherryPick 将指定提交应用到当前分支。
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

// CherryPickAbort 中止当前 cherry-pick 操作。
func (r *RepoManager) CherryPickAbort(ctx context.Context) error {
	_, err := r.runGit(ctx, TimeoutCherryPick, "cherry-pick", "--abort")
	if err != nil {
		return fmt.Errorf("git cherry-pick --abort: %w", err)
	}
	return nil
}

// CherryPickContinue 解决冲突后继续 cherry-pick。
func (r *RepoManager) CherryPickContinue(ctx context.Context) error {
	_, err := r.runGit(ctx, TimeoutCherryPick, "cherry-pick", "--continue")
	if err != nil {
		return fmt.Errorf("git cherry-pick --continue: %w", err)
	}
	return nil
}

// BisectCommand 定义 git bisect 的子命令。
type BisectCommand string

const (
	BisectStart BisectCommand = "start"
	BisectGood  BisectCommand = "good"
	BisectBad   BisectCommand = "bad"
	BisectReset BisectCommand = "reset"
	BisectSkip  BisectCommand = "skip"
	BisectView  BisectCommand = "view"
)

// Bisect 执行 git bisect 子命令。
// cmd 指定子命令类型，args 为附加参数（如 commit hash）。
func (r *RepoManager) Bisect(ctx context.Context, cmd BisectCommand, args ...string) ([]byte, error) {
	validCmds := map[BisectCommand]bool{
		BisectStart: true,
		BisectGood:  true,
		BisectBad:   true,
		BisectReset: true,
		BisectSkip:  true,
		BisectView:  true,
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
