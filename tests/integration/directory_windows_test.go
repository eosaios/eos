package integration

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/eosaios/eos/internal/testsupport"
)

// Use only local names. No SMB resource, real network drive or credential is
// needed to exercise alternate prefixes and an approval-time reparse change.
func TestSidecarWindowsDirectoryPreflight(t *testing.T) {
	h := newApprovalHarness(t)
	session := h.newSession(t, "one-shot directory approval")
	for _, c := range []struct{ id, path string }{
		{"device", `\\.\pipe\one-shot-directory`},
		{"space", "\u00a0" + `\\.\pipe\one-shot-directory`},
		{"suffix", `missing\..\ambiguous\leaf`},
	} {
		result := h.execTool(t, session, "file_mkdir", map[string]any{"path": c.path}, c.id)
		if result.Status != "denied" {
			t.Fatalf("%s was admitted: %s", c.id, result.Status)
		}
	}

	base := t.TempDir()
	dest := filepath.Join(base, "destination")
	if err := os.Mkdir(dest, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(base, "reviewed")
	pending := h.execTool(t, session, "file_mkdir", map[string]any{"path": target}, "directory-review")
	if pending.Status != "approval_required" {
		t.Fatalf("missing one-shot approval: %+v", pending)
	}
	id := outputString(t, pending.Output, "approval_id")
	// A directory junction is local and does not require a symlink privilege.
	cmd := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", "reviewed", "destination")
	cmd.Dir = base
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create local junction: %v: %s", err, out)
	}
	h.respond(t, id, "accept")
	got := h.conn.WaitForMatch(t, 15*time.Second, func(e testsupport.Event) bool {
		return e.Type == "approval.responded" && e.PayloadString("approval_id") == id
	})
	if len(got) != 1 || len(h.conn.EventsOfType("tool.executing")) != 0 {
		t.Fatalf("reparse target was not rejected before execution: %s", h.conn.TypeHistogram())
	}
	files, err := os.ReadDir(dest)
	if err != nil || len(files) != 0 {
		t.Fatalf("unexpected destination state: %v %v", files, err)
	}
}

func TestSidecarDirectorySessionGrantDoesNotTransferToReplacement(t *testing.T) {
	h := newApprovalHarness(t)
	session := h.newSession(t, "workspace directory identity")
	parent := filepath.Join(h.env.WorkspaceRoot, "parent")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	args := map[string]any{"path": filepath.Join("parent", "child")}
	first := h.execTool(t, session, "file_mkdir", args, "before-move")
	if first.Status != "approval_required" {
		t.Fatalf("first approval: %+v", first)
	}
	id := outputString(t, first.Output, "approval_id")
	if _, err := h.conn.Call("approval/respond", map[string]string{"approval_id": id, "decision": "acceptForSession"}); err != nil {
		t.Fatal(err)
	}
	h.waitToolExecuted(t, "before-move", "ok", 15*time.Second)
	if len(h.conn.WaitForMatch(t, 15*time.Second, func(e testsupport.Event) bool {
		return e.Type == "approval.responded" && e.PayloadString("approval_id") == id
	})) != 1 {
		t.Fatal("missing approval completion")
	}
	original := parent + "-original"
	if err := os.Rename(parent, original); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	next := h.execTool(t, session, "file_mkdir", args, "after-move")
	if next.Status != "approval_required" {
		t.Fatalf("reused grant on replacement: %+v", next)
	}
	h.respond(t, outputString(t, next.Output, "approval_id"), "decline")
	testsupport.MustBeDir(t, filepath.Join(original, "child"))
	testsupport.MustNotExist(t, filepath.Join(parent, "child"), "replacement inherited old grant")
}
