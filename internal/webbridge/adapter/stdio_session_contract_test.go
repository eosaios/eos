package adapter

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/eosaios/eos/pkg/coreapi"
	rpc "github.com/eosaios/eos/pkg/protocol/jsonrpc"
)

func TestGatewayHistoryAndContinuationRoutes(t *testing.T) {
	g := newReplayGateway(t, map[string]any{
		rpc.MethodEventSubscribe:     map[string]any{"subscription_id": "continuation"},
		rpc.MethodEventUnsubscribe:   map[string]any{},
		rpc.MethodSessionHistoryRead: map[string]any{"item": map[string]any{"reference": "history-ref"}, "content": "文字", "offset": 5, "total_bytes": 18, "next_offset": 11},
		rpc.MethodTurnContinue:       map[string]any{"status": "completed"},
		rpc.MethodTurnResume:         map[string]any{"status": "error"},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p, err := g.CoreReadSessionHistoryRPC(ctx, coreapi.ReadSessionHistoryRequest{SessionID: "session", Reference: "history-ref", Offset: 5, Limit: 6})
	if err != nil || p.Item.Reference != "history-ref" || p.Content != "文字" || p.Offset != 5 || p.NextOffset != 11 || p.TotalBytes != 18 {
		t.Fatalf("history page: %+v, %v", p, err)
	}
	stream, turn, err := g.CoreContinueTurnStreamRPC(ctx, "session", "")
	if err != nil || !strings.HasPrefix(turn.ID, "turn_") || turn.SessionID != "session" {
		t.Fatalf("start continuation: %+v, %v", turn, err)
	}
	select {
	case event, ok := <-stream:
		if !ok || event.TurnID != turn.ID || event.SessionID != "session" || event.Payload["status"] != "completed" {
			t.Fatalf("wrong continuation route or terminal event: %+v", event)
		}
	case <-ctx.Done():
		t.Fatal("missing terminal event")
	}
}
