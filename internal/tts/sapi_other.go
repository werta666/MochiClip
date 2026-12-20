//go:build !windows

package tts

import (
	"context"
	"errors"
)

func synthesizeLocalSAPI(_ context.Context, _ string, _ SynthesizeOptions) ([]byte, error) {
	return nil, errors.New("当前系统不支持 Windows SAPI 本地语音")
}
