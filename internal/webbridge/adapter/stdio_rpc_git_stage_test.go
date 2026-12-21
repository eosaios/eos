package adapter

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/eosaios/eos/pkg/coreapi"
	"github.com/eosaios/eos/pkg/coreapi/generated"
	protocoljsonrpc "github.com/eosaios/eos/pkg/protocol/jsonrpc"
)

func TestGitStageRPCRoundTrip(t *testing.T) {
	client, server := newPipeStdioClient(t)
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("close Git test server: %v", err)
		}
		if err := client.Close(); err != nil {
			t.Errorf("close Git test client: %v", err)
		}
	})
	type received struct {
		method string
		req    generated.GitStageRequest
		err    error
	}
	messages := make(chan received, 1)
	go func() {
		stream := protocoljsonrpc.NewStream(server, server)
		message, err := stream.ReadMessage()
		if err != nil {
			messages <- received{err: err}
			return
		}
		var req generated.GitStageRequest
		if err := json.Unmarshal(message.Request.Params, &req); err != nil {
			messages <- received{err: err}
			return
		}
		result := []byte(`{"ok":true,"processed":["partial.go"],"skipped":[{"path":"conflict.go","reason":"conflict"}]}`)
		err = stream.WriteMessage(protocoljsonrpc.Response{ID: message.Request.ID, Result: result})
		messages <- received{method: message.Request.Method, req: req, err: err}
	}()
	wantReq := coreapi.GitStageRequest{WorkspaceRoot: "/ws", Paths: []string{"partial.go", "conflict.go"}, ExpectedStageSnapshot: "stage-token", Unstage: true}
	got, err := NewStdioGateway(client).CoreGitStageRPC(context.Background(), wantReq)
	if err != nil {
		t.Fatal(err)
	}
	seen := <-messages
	if seen.err != nil || seen.method != protocoljsonrpc.MethodGitStage || !reflect.DeepEqual(seen.req, generated.GitStageRequest(wantReq)) {
		t.Fatalf("request = %+v", seen)
	}
	want := coreapi.GitStageResult{Ok: true, Processed: []string{"partial.go"}, Skipped: []coreapi.GitStageSkipped{{Path: "conflict.go", Reason: "conflict"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
}
