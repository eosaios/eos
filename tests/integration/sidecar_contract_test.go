package integration

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/eosaios/eos/internal/testsupport"
	"github.com/eosaios/eos/pkg/coreapi/generated"
	rpc "github.com/eosaios/eos/pkg/protocol/jsonrpc"
)

func callPackagedCore[T any](t *testing.T, conn *testsupport.CoreConn, method string, params any) T {
	t.Helper()
	data, err := conn.CallTimeout(method, params, 30*time.Second)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("%s result: %v", method, err)
	}
	return result
}

// The server only receives two scripted requests. Reading the original evidence
// and continuing must neither replace the failed turn nor resubmit the user input.
func TestSidecarHistoryAndContinue(t *testing.T) {
	const task = "preserve-progress-483 继续同一任务"
	h := newHarness(t,
		testsupport.NewErrorScript("denied", func(r testsupport.CapturedRequest) bool { return r.Round == 1 }, 400, ""),
		testsupport.NewTextScript("continued", testsupport.MatchUserTextContaining(task), "continued successfully"),
	)
	session := h.newSession(t, "history and continuation")
	failed := h.startTurn(t, session, task)
	event := h.conn.AssertTerminal(t, failed, 15*time.Second)
	if event.Type != "turn.failed" && event.Type != "turn.error" {
		t.Fatalf("expected model rejection, got %s", event.Type)
	}

	search := generated.SessionSearchRequest{SessionID: session, WorkspaceRoot: h.env.WorkspaceRoot, Query: "preserve-progress-483"}
	hits := callPackagedCore[[]generated.SessionSearchResult](t, h.conn, rpc.MethodSessionSearch, search)
	if len(hits) != 1 || hits[0].SessionID != session || len(hits[0].Matches) == 0 {
		t.Fatalf("missing history reference: %+v", hits)
	}
	read := generated.ReadSessionHistoryRequest{Reference: hits[0].Matches[0].Reference, SessionID: session, WorkspaceRoot: h.env.WorkspaceRoot, Limit: 22}
	first := callPackagedCore[generated.SessionHistoryPage](t, h.conn, rpc.MethodSessionHistoryRead, read)
	if first.Item.Reference != read.Reference || first.NextOffset != int64(len(first.Content)) || first.NextOffset == 0 || first.TotalBytes != int64(len(task)) {
		t.Fatalf("invalid history cursor: %+v", first)
	}
	read.Offset = first.NextOffset
	last := callPackagedCore[generated.SessionHistoryPage](t, h.conn, rpc.MethodSessionHistoryRead, read)
	if last.Offset != read.Offset || first.Content+last.Content != task || last.NextOffset != 0 {
		t.Fatalf("incorrect second page: %+v", last)
	}
	read.WorkspaceRoot = h.env.OutsideRoot
	if _, err := h.conn.Call(rpc.MethodSessionHistoryRead, read); err == nil {
		t.Fatal("history read crossed workspace boundary")
	}
	if _, err := h.conn.Call(rpc.MethodTurnContinue, generated.TurnRef{SessionID: session, TurnID: failed}); err == nil {
		t.Fatal("continuation reused the failed execution ID")
	}
	ref := generated.TurnRef{SessionID: session, TurnID: "continue-fresh"}
	next := callPackagedCore[generated.Turn](t, h.conn, rpc.MethodTurnContinue, ref)
	if next.ID != ref.TurnID || next.SessionID != session || next.Status != "running" {
		t.Fatalf("continuation was not admitted: %+v", next)
	}
	done := h.conn.AssertTerminal(t, next.ID, 15*time.Second)
	if done.Type != "turn.completed" || h.model.ScriptUseCount("continued") != 1 || h.model.ScriptUseCount("denied") != 1 {
		t.Fatalf("unexpected continuation outcome: %s", done.Type)
	}
	rows := callPackagedCore[[]generated.SessionMessage](t, h.conn, rpc.MethodSessionMessagesLoad, generated.LoadSessionMessagesRequest{SessionID: session, WorkspaceRoot: h.env.WorkspaceRoot})
	var users, replies int
	for _, row := range rows {
		if row.Role == "user" {
			users++
		}
		if row.Role == "assistant" && strings.Contains(row.Content, "continued successfully") {
			replies++
		}
	}
	if users != 1 || replies != 1 {
		t.Fatalf("persisted user messages %d, final replies %d", users, replies)
	}
}

// Exercise the signed executable's Git pipe on each CI host, including Windows.
// All Git writes are confined to a new repository with no remote.
func TestSidecarGitPipe(t *testing.T) {
	env := testsupport.NewEnv(t)
	binary, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(env.Home, "git-events.json")
	childEnv := env.CoreEnv(map[string]string{
		"GIT_TRACE2_EVENT": trace,
		"GIT_BIN":          binary, "PATH": os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_CONFIG_GLOBAL": filepath.Join(env.Home, ".gitconfig"), "GIT_TERMINAL_PROMPT": "0",
	})
	// On a deadline, distinguish a stalled Git subprocess from an unclosed
	// pipe. Log only command names and exit codes, never arguments or paths.
	defer func() {
		if !t.Failed() {
			return
		}
		data, err := os.ReadFile(trace)
		if err != nil {
			t.Log("no Git trace available")
			return
		}
		for _, line := range strings.Split(string(data), "\n") {
			var record struct {
				Event string `json:"event"`
				Name  string `json:"name"`
				Code  int    `json:"code"`
			}
			if json.Unmarshal([]byte(line), &record) != nil {
				continue
			}
			switch record.Event {
			case "cmd_name":
				t.Logf("Git start %q", record.Name)
			case "exit":
				t.Logf("Git exit %d", record.Code)
			}
		}
	}()
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Env = childEnv
		cmd.Dir = env.WorkspaceRoot
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v: %s", args[0], err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q", "-b", "main")
	run("config", "user.name", "Git fixture")
	run("config", "user.email", "git@example.invalid")
	const file = "reviewed path.txt"
	if err := os.WriteFile(filepath.Join(env.WorkspaceRoot, file), []byte("only this file\n"), 0600); err != nil {
		t.Fatal(err)
	}
	core := testsupport.LocateRealCore(t)
	conn, err := testsupport.StartCore(t, core, childEnv)
	if err != nil {
		t.Fatal(err)
	}
	repos := callPackagedCore[generated.GitReposResult](t, conn, rpc.MethodGitRepos, generated.GitReposRequest{WorkspaceRoot: env.WorkspaceRoot})
	if len(repos.Repos) != 1 || repos.Repos[0].Root == "" {
		t.Fatalf("missing real repository: %+v", repos)
	}
	root := repos.Repos[0].Root
	summary := func() generated.GitSummaryResult {
		return callPackagedCore[generated.GitSummaryResult](t, conn, rpc.MethodGitSummary, generated.GitSummaryRequest{WorkspaceRoot: root, ExactRoot: true, IncludeSnapshot: true})
	}
	before := summary()
	if before.StageSnapshot == "" {
		t.Fatal("missing stage snapshot")
	}
	result := callPackagedCore[generated.GitStageResult](t, conn, rpc.MethodGitStage, generated.GitStageRequest{WorkspaceRoot: root, Paths: []string{file}, ExpectedStageSnapshot: before.StageSnapshot})
	if !result.Ok || len(result.Processed) != 1 || result.Processed[0] != file || len(result.Skipped) != 0 || run("diff", "--cached", "--name-only") != file {
		t.Fatalf("staging through stdin failed: %+v", result)
	}
	reviewed := summary()
	if reviewed.Snapshot == "" {
		t.Fatal("missing commit snapshot")
	}
	// More than one pipe buffer. The hook fills stderr before rejecting,
	// then the reviewed retry must receive every byte through commit -F -.
	hook := filepath.Join(env.WorkspaceRoot, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nprintf '%131072s\\n' x >&2\necho sidecar-git-rejected >&2\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	message := "reviewed commit\n\n" + strings.Repeat("segment 0123456789\n", 8192) + "end-of-input"
	req := generated.GitCommitRequest{WorkspaceRoot: root, ExpectedSnapshot: reviewed.Snapshot, Message: message}
	if _, err := conn.CallTimeout(rpc.MethodGitCommit, req, 30*time.Second); err == nil || !strings.Contains(err.Error(), "sidecar-git-rejected") {
		t.Fatalf("lost Git stderr: %v", err)
	}
	if !summary().Unborn || run("diff", "--cached", "--name-only") != file {
		t.Fatal("rejected commit changed HEAD or staged paths")
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	req.ExpectedSnapshot = summary().Snapshot
	commit := callPackagedCore[generated.GitCommitResult](t, conn, rpc.MethodGitCommit, req)
	if commit.Hash != run("rev-parse", "HEAD") || run("log", "-1", "--format=%B") != message || run("status", "--porcelain") != "" || run("rev-list", "--count", "HEAD") != "1" {
		t.Fatal("Git commit bytes, count or index do not match the reviewed operation")
	}
}
