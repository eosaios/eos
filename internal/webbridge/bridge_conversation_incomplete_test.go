package webbridge

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1
// 本文件基于 EOS 非商用许可证 v1.1 发布，详见 LICENSE。
// 商业使用请联系版权人获得商业授权。

import (
	"strings"
	"testing"
)

func TestBackgroundWaitAndInterruptKeepRuntimeStatusAccurate(t *testing.T) {
	s, session := incompleteBridge()
	s.handleConversationEventLocked(incompleteFrame(session, "turn.background_wait", map[string]any{"phase": "waiting"}))
	msg := findSessionMessageByID(session, "assistant-1")
	if row := lastStatusItem(msg); msg.State != "waiting" || row == nil || row.Status != "waiting" {
		t.Fatalf("background wait did not produce an active status: %+v", msg)
	}
	s.handleConversationEventLocked(incompleteFrame(session, "turn.background_wait", map[string]any{"phase": "settled"}))
	if row := lastStatusItem(msg); msg.State != "streaming" || row == nil || row.Status != "completed" || len(msg.Items) != 1 {
		t.Fatalf("status did not settle in place: %+v", msg)
	}
	s.handleConversationEventLocked(incompleteFrame(session, "turn.interrupted", map[string]any{"tool_shutdown_pending": true}))
	if row := lastStatusItem(msg); session.Running || !session.NeedsAttention || row == nil || !strings.Contains(row.Text, "核实工具是否退出") {
		t.Fatalf("interrupt did not preserve pending tool shutdown: %+v", msg)
	}
}

// 未完成的原因挂在消息上，并随会话保存、重载不丢：原因编在内核说明行的
// item id 里，重载时据此还原。
func TestIncompleteReasonIsMarkedAndSurvivesReload(t *testing.T) {
	s, session := incompleteBridge(textItems("半截的回答")...)
	s.handleConversationEventLocked(incompleteFrame(session, "turn.item_completed", kernelNotice("turn-1", "max_output_tokens")))
	s.handleConversationEventLocked(incompleteFrame(session, "turn.completed", map[string]any{
		"status": "incomplete", "reason": "max_output_tokens",
	}))
	msg := findSessionMessageByID(session, "assistant-1")
	if msg.IncompleteReason != "max_output_tokens" {
		t.Fatalf("IncompleteReason = %q, want max_output_tokens", msg.IncompleteReason)
	}

	restored := chatMessagesFromRuntime(sessionMessagesFromChatMessage(*msg))
	if len(restored) != 1 {
		t.Fatalf("restored %d messages, want 1", len(restored))
	}
	got := restored[0]
	if got.IncompleteReason != "max_output_tokens" {
		t.Fatalf("reason lost on reload: %q", got.IncompleteReason)
	}
	row := lastStatusItem(&got)
	if row == nil || row.Level != "warning" || !strings.Contains(row.Text, "内容不完整") {
		t.Fatalf("explanation row lost on reload: %+v", got.Items)
	}
	if got.Items[0].Text != "半截的回答" {
		t.Fatalf("content lost on reload: %q", got.Items[0].Text)
	}
}

// 没见过的原因不猜含义（归为 unknown），但仍然按未完成处理。
func TestUnknownIncompleteReasonIsNormalizedNotGuessed(t *testing.T) {
	s, session := incompleteBridge(textItems("半截的回答")...)
	s.handleConversationEventLocked(incompleteFrame(session, "turn.completed", map[string]any{
		"status": "incomplete", "reason": "something_new",
	}))
	msg := findSessionMessageByID(session, "assistant-1")
	if msg.IncompleteReason != "unknown" {
		t.Fatalf("IncompleteReason = %q, want unknown", msg.IncompleteReason)
	}
}

func TestNormalCompletionHasNoIncompleteMark(t *testing.T) {
	s, session := incompleteBridge(textItems("完整的回答")...)
	s.handleConversationEventLocked(incompleteFrame(session, "turn.completed", map[string]any{"status": "completed"}))
	msg := findSessionMessageByID(session, "assistant-1")
	if msg.IncompleteReason != "" || lastStatusItem(msg) != nil {
		t.Fatalf("a normal completion must stay unmarked: %+v", msg)
	}
}

func TestIncompleteReasonFromItemID(t *testing.T) {
	for _, tc := range []struct{ id, want string }{
		{"turn-7_incomplete_max_output_tokens", "max_output_tokens"},
		{"turn-7_incomplete_Something-New", "unknown"},
		{"turn-7_incomplete_", ""},
		{"turn-7_msg_1", ""},
		{"status", ""},
	} {
		if got := incompleteReasonFromItemID(tc.id); got != tc.want {
			t.Fatalf("incompleteReasonFromItemID(%q) = %q, want %q", tc.id, got, tc.want)
		}
	}
}

func TestAuthoritativeTerminalRecoversMissingItemEvents(t *testing.T) {
	s, session := incompleteBridge()
	s.handleConversationEventLocked(incompleteFrame(session, "turn.completed", map[string]any{
		"status": "completed",
		"result": map[string]any{"execution": "paused", "delivery": "partial", "reason": "provider_paused", "recovery": "unavailable"},
		"items":  []any{map[string]any{"id": "turn-1_msg_1", "kind": "agent_message", "text": "committed partial output"}},
	}))
	msg := findSessionMessageByID(session, "assistant-1")
	if msg.IncompleteReason != "provider_paused" || msg.TurnResult == nil || msg.TurnResult.Delivery != "partial" {
		t.Fatalf("result not projected: %+v", msg)
	}
	if len(msg.Items) != 1 || msg.Items[0].Text != "committed partial output" || session.Running {
		t.Fatalf("terminal did not reconcile missing streamed item: %+v", msg)
	}
}
