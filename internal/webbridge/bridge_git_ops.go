package webbridge

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1
// 本文件基于 EOS 非商用许可证 v1.1 发布，详见 LICENSE。
// 商业使用请联系版权人获得商业授权。

import (
	"context"
	"strings"

	"github.com/eosaios/eos/pkg/coreapi"
)

// WorkspaceGitRepoCard 是提交/推送操作台里单个仓库的卡片：仓库根、显示名、
// 是否主仓库 + 与顶栏徽标同构的概览。
type WorkspaceGitRepoCard struct {
	Submodule bool                `json:"submodule"`
	Root      string              `json:"root"`
	Name      string              `json:"name,omitempty"`
	Primary   bool                `json:"primary"`
	Summary   WorkspaceGitSummary `json:"summary"`
}

// WorkspaceGitRepos 是 git 操作台的数据源。Ok=false 表示内核过旧（无
// git/repos 方法）或查询失败：前端静默隐藏操作台，只保留顶栏徽标；
// Ok=true 且 Repos 为空表示当前工作区没有 git 仓库。
type WorkspaceGitRepos struct {
	WorktreeVersion uint32                 `json:"worktreeVersion"`
	ScanLimited     bool                   `json:"scanLimited"`
	Ok              bool                   `json:"ok"`
	Error           string                 `json:"error,omitempty"`
	Repos           []WorkspaceGitRepoCard `json:"repos"`
}

// GetWorkspaceGitRepos 枚举工作区相关仓库（主仓库 + 一级子仓库）及各自
// 概览。变更统计来自各仓库自身的 git status（.gitignore 由 git 生效）。
func (s *BridgeService) GetWorkspaceGitRepos(workspaceRoot string) WorkspaceGitRepos {
	if s == nil {
		return WorkspaceGitRepos{}
	}
	gateway := s.runtimeGatewayClient()
	if gateway == nil {
		return WorkspaceGitRepos{}
	}
	result, err := gateway.CoreGitReposRPC(coreCtx(), workspaceRoot)
	if err != nil {
		return WorkspaceGitRepos{Error: err.Error()}
	}
	repos := make([]WorkspaceGitRepoCard, 0, len(result.Repos))
	for _, repo := range result.Repos {
		summary := workspaceGitSummary(repo.Summary)
		if repo.Error != "" {
			summary.Ok = false
			summary.Error = repo.Error
		}
		repos = append(repos, WorkspaceGitRepoCard{
			Root: repo.Root, Name: repo.Name, Primary: repo.Primary, Submodule: repo.Submodule, Summary: summary,
		})
	}
	return WorkspaceGitRepos{Ok: true, Repos: repos, ScanLimited: result.ScanLimited, WorktreeVersion: result.WorktreeVersion}

}

// GitOpResult 是无返回值 git 操作（暂存/放弃合并）的统一结果。
type GitOpResult struct {
	Ok    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// GitCommitOpResult 是 git/commit 的结果：成功带新提交 hash 与分支。
type GitCommitOpResult struct {
	GitOpResult
	Hash   string `json:"hash,omitempty"`
	Branch string `json:"branch,omitempty"`
}

// GitPushOpResult 是 git/push 的结果。Status 取值：pushed /
// merged_then_pushed / conflict / merge_pending。
type GitPushOpResult struct {
	GitOpResult
	Status    string   `json:"status,omitempty"`
	Branch    string   `json:"branch,omitempty"`
	Conflicts []string `json:"conflicts,omitempty"`
}

// GitSuggestMessageOpResult 是 git/suggest_message 的结果：AI 生成的
// Conventional Commits 提交信息（用户确认前可编辑）。
type GitSuggestMessageOpResult struct {
	GitOpResult
	Message string `json:"message,omitempty"`
}

type GitStageOpResult struct {
	GitOpResult
	Processed []string                  `json:"processed"`
	Skipped   []coreapi.GitStageSkipped `json:"skipped"`
}

// GitStage 透传选择、审阅快照和内核逐项结果。
func (s *BridgeService) GitStage(workspaceRoot string, paths []string, all, unstage bool, expectedStageSnapshot string) GitStageOpResult {
	if s == nil {
		return GitStageOpResult{}
	}
	gateway := s.runtimeGatewayClient()
	if gateway == nil {
		return GitStageOpResult{}
	}
	result, err := gateway.CoreGitStageRPC(coreCtx(), coreapi.GitStageRequest{
		WorkspaceRoot: workspaceRoot, Paths: paths, All: all, Unstage: unstage,
		ExpectedStageSnapshot: expectedStageSnapshot,
	})
	if err != nil {
		return GitStageOpResult{GitOpResult: GitOpResult{Error: err.Error()}}
	}
	return GitStageOpResult{GitOpResult: GitOpResult{Ok: result.Ok}, Processed: result.Processed, Skipped: result.Skipped}
}

// GitCommit 以给定 message 提交暂存区。merge 进行中时该提交即冲突解决
// 的收尾合并提交。
func (s *BridgeService) GitCommit(workspaceRoot, message string) GitCommitOpResult {
	if s == nil {
		return GitCommitOpResult{}
	}
	gateway := s.runtimeGatewayClient()
	if gateway == nil {
		return GitCommitOpResult{}
	}
	result, err := gateway.CoreGitCommitRPC(coreCtx(), workspaceRoot, message)
	if err != nil {
		return GitCommitOpResult{GitOpResult: GitOpResult{Error: err.Error()}}
	}
	return GitCommitOpResult{
		GitOpResult: GitOpResult{Ok: true},
		Hash:        strings.TrimSpace(result.Hash),
		Branch:      strings.TrimSpace(result.Branch),
	}
}

// GitPush 推送：内核先 fetch，落后上游时自动 merge，冲突时返回 conflict
// 与未解决文件列表（merge 保持现场，等 AI 自动解决或人工处理）。
func (s *BridgeService) GitPush(workspaceRoot string) GitPushOpResult {
	if s == nil {
		return GitPushOpResult{}
	}
	gateway := s.runtimeGatewayClient()
	if gateway == nil {
		return GitPushOpResult{}
	}
	result, err := gateway.CoreGitPushRPC(coreCtx(), strings.TrimSpace(workspaceRoot))
	if err != nil {
		return GitPushOpResult{GitOpResult: GitOpResult{Error: err.Error()}}
	}
	conflicts := make([]string, 0, len(result.Conflicts))
	for _, conflict := range result.Conflicts {
		conflicts = append(conflicts, strings.TrimSpace(conflict))
	}
	return GitPushOpResult{
		GitOpResult: GitOpResult{Ok: true},
		Status:      strings.TrimSpace(result.Status),
		Branch:      strings.TrimSpace(result.Branch),
		Conflicts:   conflicts,
	}
}

// GitAbortMerge 放弃进行中的 merge，回到合并前状态（冲突面板的逃生口）。
func (s *BridgeService) GitAbortMerge(workspaceRoot string) GitOpResult {
	if s == nil {
		return GitOpResult{}
	}
	gateway := s.runtimeGatewayClient()
	if gateway == nil {
		return GitOpResult{}
	}
	if err := gateway.CoreGitMergeAbortRPC(coreCtx(), strings.TrimSpace(workspaceRoot)); err != nil {
		return GitOpResult{Error: err.Error()}
	}
	return GitOpResult{Ok: true}
}

type gitWorktreeGateway interface {
	CoreGitRepoRPC(context.Context, string) (coreapi.GitSummaryResult, error)
	CoreGitWorktreeDiffRPC(context.Context, coreapi.GitDiffRequest) (coreapi.GitTextResult, error)
	CoreGitSyncRPC(context.Context, coreapi.GitSyncRequest) (coreapi.GitPushResult, error)
	CoreGitCommitReviewedRPC(context.Context, coreapi.GitCommitRequest) (coreapi.GitCommitResult, error)
}

type GitDiffOpResult struct {
	GitOpResult
	Text string `json:"text"`
}

func (s *BridgeService) GetWorkspaceGitRepo(root string) WorkspaceGitSummary {
	gateway, ok := s.runtimeGatewayClient().(gitWorktreeGateway)
	if !ok {
		return WorkspaceGitSummary{Error: "Git service unavailable"}
	}
	result, err := gateway.CoreGitRepoRPC(coreCtx(), root)
	if err != nil {
		return WorkspaceGitSummary{Error: err.Error()}
	}
	return workspaceGitSummary(result)
}

func (s *BridgeService) GitWorktreeDiff(root, path, mode, originalPath string) GitDiffOpResult {
	gateway, ok := s.runtimeGatewayClient().(gitWorktreeGateway)
	if !ok {
		return GitDiffOpResult{GitOpResult: GitOpResult{Error: "Git service unavailable"}}
	}
	result, err := gateway.CoreGitWorktreeDiffRPC(coreCtx(), coreapi.GitDiffRequest{WorkspaceRoot: root, Path: path, Mode: mode, OriginalPath: originalPath})
	if err != nil {
		return GitDiffOpResult{GitOpResult: GitOpResult{Error: err.Error()}}
	}
	return GitDiffOpResult{GitOpResult: GitOpResult{Ok: true}, Text: result.Text}
}

func (s *BridgeService) GitSync(root, operation string) GitOpResult {
	gateway, ok := s.runtimeGatewayClient().(gitWorktreeGateway)
	if !ok {
		return GitOpResult{Error: "Git service unavailable"}
	}
	if _, err := gateway.CoreGitSyncRPC(coreCtx(), coreapi.GitSyncRequest{WorkspaceRoot: root, Operation: operation}); err != nil {
		return GitOpResult{Error: err.Error()}
	}
	return GitOpResult{Ok: true}
}

func (s *BridgeService) GitCommitReviewed(root, message, snapshot string) GitCommitOpResult {
	gateway, ok := s.runtimeGatewayClient().(gitWorktreeGateway)
	if !ok || snapshot == "" {
		return GitCommitOpResult{GitOpResult: GitOpResult{Error: "No reviewed Git index snapshot is available"}}
	}
	result, err := gateway.CoreGitCommitReviewedRPC(coreCtx(), coreapi.GitCommitRequest{WorkspaceRoot: root, Message: message, ExpectedSnapshot: snapshot})
	if err != nil {
		return GitCommitOpResult{GitOpResult: GitOpResult{Error: err.Error()}}
	}
	return GitCommitOpResult{GitOpResult: GitOpResult{Ok: true}, Hash: result.Hash, Branch: result.Branch}
}
