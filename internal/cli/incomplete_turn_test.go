package cli

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/eosaios/eos/internal/testexec"
	"github.com/eosaios/eos/pkg/coreapi"
	sidecarclient "github.com/eosaios/eos/pkg/coreapi/sidecar/client"
	"github.com/eosaios/eos/pkg/protocol"
)

func TestHeadlessIncompleteTurnPreservesPartialOutputAndReturnsError(t *testing.T) {
	const partial = "Build started, exit status pending"
	for _, format := range []string{"text", "stream-json"} {
		t.Run(format, func(t *testing.T) {
			events := make(chan protocol.Envelope, 2)
			started := make(chan coreapi.StartTurnRequest, 1)
			release := make(chan struct{})
			defer close(release)
			engine := &printTestEngine{
				state:    printTestStateService{},
				sessions: printTestSessionService{session: coreapi.Session{ID: "session-incomplete"}},
				turns:    printTestTurnService{started: started, release: release},
				events:   printTestEventSubscriber{events: events},
			}
			go func() {
				req := <-started
				events <- protocol.NewEvent(protocol.EventTypeTurnItemDelta, protocol.EventOptions{
					SessionID: req.SessionID, TurnID: req.TurnID,
					Payload: map[string]any{"delta_type": "text", "delta": partial},
				})
				events <- protocol.NewEvent(protocol.EventTypeTurnCompleted, protocol.EventOptions{
					SessionID: req.SessionID, TurnID: req.TurnID,
					Payload: map[string]any{"status": "incomplete", "reason": "iteration_limit"},
				})
			}()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()

			var turnErr error
			output := captureStdout(t, func() {
				if format == "stream-json" {
					turnErr = runStreamJSONTurn(ctx, engine, "build and verify", time.Now(), "")
				} else {
					_, turnErr = runSingleTurn(ctx, engine, "build and verify", "text", "")
				}
			})

			if turnErr == nil || !strings.Contains(turnErr.Error(), "iteration_limit") {
				t.Errorf("turn error = %v, want incomplete with iteration_limit", turnErr)
			}
			if format == "text" {
				if output != partial {
					t.Errorf("partial output = %q, want %q", output, partial)
				}
				return
			}
			lines := strings.Split(strings.TrimSpace(output), "\n")
			var terminal map[string]any
			if err := json.Unmarshal([]byte(lines[len(lines)-1]), &terminal); err != nil {
				t.Fatalf("decode terminal event: %v", err)
			}
			if terminal["type"] != "turn.completed" || terminal["status"] != "incomplete" || terminal["reason"] != "iteration_limit" {
				t.Errorf("terminal event = %v", terminal)
			}
			if !strings.Contains(output, partial) {
				t.Errorf("stream lost partial output: %s", output)
			}
		})
	}
}

func TestExecIncompleteExitStatus(t *testing.T) {
	const authoritative = "你好，世界，最终结果待确认"
	fixture := testexec.RPCServerWithTerminal(t, sidecarclient.RequiredMethods, map[string]any{
		"status": "completed",
		"result": map[string]any{"execution": "ended", "delivery": "partial", "reason": "iteration_limit", "recovery": "resume"},
		"items":  []any{map[string]any{"kind": "agent_message", "text": authoritative}},
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	binary := filepath.Join(t.TempDir(), testexec.Name("eos"))
	build := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", binary, "../..")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}
	testHome := t.TempDir()
	t.Setenv("HOME", testHome)
	t.Setenv("USERPROFILE", testHome)
	t.Setenv("EOS_CORE_PATH", fixture)
	t.Setenv("EOS_CORE_MANIFEST", "")
	t.Setenv("EOS_CORE_STORE_DIR", t.TempDir())
	for _, format := range []string{"text", "stream-json"} {
		t.Run(format, func(t *testing.T) {
			cmd := exec.CommandContext(ctx, binary, "exec", "--output", format, "verify fixture")
			cmd.Dir = t.TempDir()
			output, err := cmd.CombinedOutput()
			var exitError *exec.ExitError
			if !errors.As(err, &exitError) || exitError.ExitCode() != 1 || !strings.Contains(string(output), "iteration_limit") {
				t.Fatalf("exit = %v, output = %s", err, output)
			}
			if format == "stream-json" && !strings.Contains(string(output), `"delivery":"partial"`) {
				t.Fatalf("JSONL lost the Core delivery assessment: %s", output)
			}
			if !strings.Contains(string(output), authoritative) {
				t.Fatalf("missing authoritative output after a dropped item event: %s", output)
			}
		})
	}
}
