package webbridge

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/eosaios/eos/pkg/coreapi"
)

func TestGitStageDispatch(t *testing.T) {
	gateway := &chatSessionsGatewayStub{}
	server := &Server{bridge: &BridgeService{runtimeGateway: gateway}}
	args := []json.RawMessage{json.RawMessage(`"/repo"`), json.RawMessage(`["partial.go","conflict"]`), json.RawMessage(`false`), json.RawMessage(`true`), json.RawMessage(`"stage-token"`)}
	got, err := server.dispatchCall("BridgeService.GitStage", args)
	if err != nil {
		t.Fatal(err)
	}
	want := GitStageOpResult{GitOpResult: GitOpResult{Ok: true}, Processed: []string{"a.go"}, Skipped: []coreapi.GitStageSkipped{{Path: "conflict", Reason: "conflict"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	wantRequest := coreapi.GitStageRequest{WorkspaceRoot: "/repo", Paths: []string{"partial.go", "conflict"}, Unstage: true, ExpectedStageSnapshot: "stage-token"}
	if !reflect.DeepEqual(gateway.stageCalls, []coreapi.GitStageRequest{wantRequest}) {
		t.Fatalf("requests = %+v", gateway.stageCalls)
	}
}
