//go:build windows

package tts

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// synthesizeLocalSAPI uses Windows built-in System.Speech (100% offline, zero API key).
func synthesizeLocalSAPI(ctx context.Context, text string, opts SynthesizeOptions) ([]byte, error) {
	tmpWav := opts.OutPath + ".sapi.wav"
	defer os.Remove(tmpWav)

	rateVal := parseSAPIRate(opts.Rate)
	voiceHint := strings.TrimSpace(opts.Voice)
	if strings.HasPrefix(strings.ToLower(voiceHint), "zh-") || voiceHint == "" {
		voiceHint = "Huihui"
	} else if strings.HasPrefix(strings.ToLower(voiceHint), "en-") {
		voiceHint = "Zira"
	}

	psScript := `$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Speech
$synth = New-Object System.Speech.Synthesis.SpeechSynthesizer
$hint = $env:MOCHI_TTS_HINT
$matched = $synth.GetInstalledVoices() | Where-Object { $_.Enabled -and $_.VoiceInfo.Name -like "*$hint*" } | Select-Object -First 1
if ($matched) { $synth.SelectVoice($matched.VoiceInfo.Name) }
$synth.Rate = [int]$env:MOCHI_TTS_RATE
$synth.SetOutputToWaveFile($env:MOCHI_TTS_OUT)
$synth.Speak($env:MOCHI_TTS_TEXT)
$synth.Dispose()
`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Env = append(os.Environ(),
		"MOCHI_TTS_HINT="+voiceHint,
		"MOCHI_TTS_RATE="+strconv.Itoa(rateVal),
		"MOCHI_TTS_OUT="+tmpWav,
		"MOCHI_TTS_TEXT="+text,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("Windows 本地 SAPI 合成失败: %w %s", err, strings.TrimSpace(string(out)))
	}
	b, err := os.ReadFile(tmpWav)
	if err != nil {
		return nil, err
	}
	if len(b) < 64 {
		return nil, errors.New("Windows SAPI 输出音频为空")
	}
	return b, nil
}

func parseSAPIRate(rate string) int {
	r := strings.TrimSpace(strings.TrimSuffix(rate, "%"))
	r = strings.TrimPrefix(r, "+")
	n, err := strconv.Atoi(r)
	if err != nil {
		return 0
	}
	// Map -50%..+50% to SAPI -5..+5
	v := n / 10
	if v < -5 {
		v = -5
	}
	if v > 5 {
		v = 5
	}
	return v
}
