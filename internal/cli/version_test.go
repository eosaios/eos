package cli

// Copyright (c) 2026 EOSAIOS
// SPDX-License-Identifier: EOS-NCL-1.1
// 本文件基于 EOS 非商用许可证 v1.1 发布，详见 LICENSE。
// 商业使用请联系版权人获得商业授权。

import (
	"io"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/eosaios/eos/internal/version"
)

const (
	copyrightEN = "© 2026 EOS AI OS. All rights reserved. · https://eosaios.com"
	copyrightZH = "© 2026 EOS AI OS. 保留所有权利。 · https://eosaios.com"
)

// TestPrintVersionOutput 验证版本输出包含 AppVersion 与运行平台。
func TestPrintVersionOutput(t *testing.T) {
	t.Setenv("EOS_LANG", "en")

	output := captureStdout(t, printVersion)
	if !strings.Contains(output, version.AppVersion) {
		t.Fatalf("version output missing AppVersion %q: %s", version.AppVersion, output)
	}
	if !strings.Contains(output, runtime.GOOS) {
		t.Fatalf("version output missing GOOS %q: %s", runtime.GOOS, output)
	}
	if !strings.Contains(output, copyrightEN) {
		t.Fatalf("version output missing copyright/website line: %s", output)
	}
}

// TestPrintVersionCopyrightFollowsLanguage 验证版权行跟随根命令的界面语言：
// 中文环境（含未设置 EOS_LANG 的默认）显示「保留所有权利。」，英文环境显示英文句。
func TestPrintVersionCopyrightFollowsLanguage(t *testing.T) {
	for lang, want := range map[string]string{"": copyrightZH, "zh": copyrightZH, "en": copyrightEN} {
		t.Run("EOS_LANG="+lang, func(t *testing.T) {
			t.Setenv("EOS_LANG", lang)
			if output := captureStdout(t, printVersion); !strings.Contains(output, want) {
				t.Fatalf("version output missing %q: %s", want, output)
			}
		})
	}
}

// TestRootVersionFlagRegistered 验证根命令已注册 --version 标志。
func TestRootVersionFlagRegistered(t *testing.T) {
	if rootCmd.Flags().Lookup("version") == nil {
		t.Fatal("--version flag not registered on root command")
	}
}

// TestRootRunShortCircuitsOnVersionFlag 验证 --version 标志下根命令
// 只打印版本即返回，不进入交互式 TUI（若缺失短路，Run 会阻塞启动 TUI）。
func TestRootRunShortCircuitsOnVersionFlag(t *testing.T) {
	cliShowVersion = true
	t.Cleanup(func() { cliShowVersion = false })

	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	origStdout := os.Stdout
	os.Stdout = wOut
	t.Cleanup(func() { os.Stdout = origStdout })

	if err := rootCmd.RunE(rootCmd, nil); err != nil {
		t.Fatalf("version root command: %v", err)
	}
	_ = wOut.Close()

	output, _ := io.ReadAll(rOut)
	if !strings.Contains(string(output), version.AppVersion) {
		t.Fatalf("expected version output, got: %s", output)
	}
}
