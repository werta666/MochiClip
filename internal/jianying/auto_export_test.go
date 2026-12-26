package jianying

import (
	"context"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestAutoExportHelpers(t *testing.T) {
	if !compareVersionDesc("11.4.1.14443", "10.6.0.14057") {
		t.Fatal("expected 11.4.1 > 10.6.0")
	}
	if compareVersionDesc("10.3.0", "10.6.0") {
		t.Fatal("expected 10.3.0 < 10.6.0")
	}
	if got := sanitizeFilename(`a/b:c*d?e"f<g>h|i.mp4`); got != "a_b_c_d_e_f_g_h_i.mp4" {
		t.Fatalf("unexpected sanitized filename: %q", got)
	}
	if runtime.GOOS == "windows" {
		exe := DetectJianyingExe()
		if exe == "" {
			t.Skip("JianyingPro.exe not installed on this host")
		}
		if _, err := os.Stat(exe); err != nil {
			t.Fatalf("detected exe does not exist: %s (%v)", exe, err)
		}
		t.Logf("detected JianyingPro.exe: %s", exe)
	}
}

func TestAutoExportLive(t *testing.T) {
	if os.Getenv("MOCHI_LIVE_JY_EXPORT") != "1" {
		t.Skip("set MOCHI_LIVE_JY_EXPORT=1 to run live Jianying export test")
	}
	draft := os.Getenv("MOCHI_JY_DRAFT")
	if draft == "" {
		draft = "规则成片_02_1222_1953"
	}
	outDir := os.Getenv("MOCHI_JY_OUT")
	if outDir == "" {
		outDir = `E:\My code life\MochiClip\build\jy_live_test`
	}
	dbgDir := os.Getenv("MOCHI_JY_DEBUG")
	dryRun := os.Getenv("MOCHI_JY_DRYRUN") == "1"

	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()
	res, err := AutoExportDraft(ctx, AutoExportRequest{
		DraftName:  draft,
		OutputDir:  outDir,
		TimeoutSec: 180,
		ReturnHome: true,
		DryRun:     dryRun,
		DebugDir:   dbgDir,
	})
	if res != nil {
		for _, s := range res.Steps {
			t.Logf("STEP: %s", s)
		}
		t.Logf("RESULT: output=%q exportDir=%q size=%d elapsed=%.1fs dryRun=%v", res.OutputPath, res.ExportDir, res.FileSize, res.ElapsedSec, res.DryRun)
	}
	if err != nil {
		t.Fatalf("AutoExportDraft failed: %v", err)
	}
}
