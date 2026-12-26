//go:build !windows

package jianying

import (
	"context"
	"errors"
)

// DetectJianyingExe is only supported on Windows.
func DetectJianyingExe() string { return "" }

// AutoExportDraft is only supported on Windows.
func AutoExportDraft(_ context.Context, _ AutoExportRequest) (*AutoExportResult, error) {
	return nil, errors.New("剪映自动导出仅支持 Windows 10/11")
}
