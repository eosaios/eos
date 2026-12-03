package webbridge

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1
// 本文件基于 EOS 非商用许可证 v1.1 发布，详见 LICENSE。
// 商业使用请联系版权人获得商业授权。

import (
	"encoding/json"

	"github.com/eosaios/eos/pkg/coreapi"
	"github.com/eosaios/eos/pkg/protocol/jsonrpc"
)

func (s *BridgeService) InstructionsSnapshot(req coreapi.InstructionsRequest) (coreapi.InstructionsSnapshot, error) {
	return instructionRPC[coreapi.InstructionsSnapshot](s, jsonrpc.MethodConfigInstructionsSnapshot, req)
}

func (s *BridgeService) SaveInstructions(req coreapi.SaveInstructionsRequest) (coreapi.InstructionDocument, error) {
	return instructionRPC[coreapi.InstructionDocument](s, jsonrpc.MethodConfigInstructionsSave, req)
}

func (s *BridgeService) InitInstructions(req coreapi.InstructionsRequest) (coreapi.InstructionDocument, error) {
	return instructionRPC[coreapi.InstructionDocument](s, jsonrpc.MethodConfigInstructionsInit, req)
}

func instructionRPC[T any](s *BridgeService, method string, request any) (T, error) {
	var result T
	gateway, err := requireRuntimeGateway(s)
	if err != nil {
		return result, err
	}
	params, err := json.Marshal(request)
	if err != nil {
		return result, err
	}
	raw, err := gateway.CoreCallRPC(coreCtx(), method, params)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(raw, &result)
	return result, err
}
