package coreapi

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1

import (
	"encoding/json"
	"strings"

	"github.com/eosaios/eos/pkg/coreapi/generated"
)

// TurnResult is Core's execution and delivery assessment.
type TurnResult = generated.TurnResult

// DecodeTurnResult reads an assessment from an event or persisted message.
func DecodeTurnResult(raw any) *TurnResult {
	if raw == nil {
		return nil
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var result TurnResult
	if err := json.Unmarshal(body, &result); err != nil || result.Execution == "" || result.Delivery == "" {
		return nil
	}
	return &result
}

// TurnIncompleteReason projects an explicit delivery assessment, with old event payloads
// supporting the legacy status/reason pair.
func TurnIncompleteReason(payload map[string]any) string {
	if result := DecodeTurnResult(payload["result"]); result != nil {
		switch result.Delivery {
		case "incomplete", "partial", "failed":
			if result.Reason == "" {
				return "unknown"
			}
			return result.Reason
		case "complete", "not_applicable":
			return ""
		default:
			return "unknown"
		}
	}
	status, _ := payload["status"].(string)
	if !strings.EqualFold(strings.TrimSpace(status), "incomplete") {
		return ""
	}
	reason, _ := payload["reason"].(string)
	if normalized := LegacyIncompleteReason(reason); normalized != "" {
		return normalized
	}
	return "unknown"
}

// LegacyIncompleteReason is used for records that predate Core's result field.
func LegacyIncompleteReason(reason string) string {
	switch reason = strings.ToLower(strings.TrimSpace(reason)); reason {
	case "", "max_output_tokens", "content_filter", "iteration_limit", "empty_response", "reasoning_only", "provider_paused", "unknown_stop",
		"background_task_unverified", "background_task_failed", "no_progress", "goal_budget_limited", "managed_credits_limited":
		return reason
	default:
		return "unknown"
	}
}
