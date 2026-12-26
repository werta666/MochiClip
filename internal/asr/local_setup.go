package asr

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"mochiclip/internal/procutil"
)

const (
	SenseVoiceRepoID = "iic/SenseVoiceSmall"
	VADRepoID        = "iic/speech_fsmn_vad_zh-cn-16k-common-pytorch"
	PipMirrorTsinghua = "https://pypi.tuna.tsinghua.edu.cn/simple"
	PipMirrorAliyun   = "https://mirrors.aliyun.com/pypi/simple/"
)

// Embedded self-contained FunASR runner mirroring the reference workflow's VAD segmentation,
// rich-tag cleanup, pure-ASCII model lookup, and sentence splitting — with zero external path deps.
const builtInFunASRRunnerPy = `# -*- coding: utf-8 -*-
import argparse
import json
import os
import re
import subprocess
import sys
import time
from pathlib import Path

_RICH_TAG = re.compile(r"<\|[^|>]*\|>")

def clean_text(text: str) -> str:
    return _RICH_TAG.sub("", text).strip()

def emit(kind: str, msg: str, **extra) -> None:
    print(f"[{kind}] {msg} {json.dumps(extra, ensure_ascii=False) if extra else ''}".rstrip(), flush=True)

def find_local_model(cache_dir: Path, slug_dash: str, slug_slash: str):
    cands = [
        cache_dir / "models" / slug_dash / "snapshots" / "master",
        cache_dir / "models" / slug_dash,
        cache_dir / "models" / slug_slash,
        cache_dir / slug_dash,
        cache_dir / slug_slash,
    ]
    for c in cands:
        if c.is_dir() and any(c.iterdir()):
            return str(c)
    return None

def extract_audio(video: Path, tmp_wav: Path, ffmpeg_bin: str) -> bool:
    cmd = [ffmpeg_bin or "ffmpeg", "-y", "-i", str(video), "-vn", "-ac", "1", "-ar", "16000", "-f", "wav", str(tmp_wav)]
    p = subprocess.run(cmd, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=600)
    return p.returncode == 0 and tmp_wav.exists() and tmp_wav.stat().st_size > 1000

def load_model(cache_dir: Path, device: str, model_id: str):
    from funasr import AutoModel
    cache_dir.mkdir(parents=True, exist_ok=True)
    sense = find_local_model(cache_dir, "iic--SenseVoiceSmall", "iic/SenseVoiceSmall")
    vad = find_local_model(cache_dir, "iic--speech_fsmn_vad_zh-cn-16k-common-pytorch", "iic/speech_fsmn_vad_zh-cn-16k-common-pytorch")
    if device == "auto":
        try:
            import torch
            device = "cuda" if torch.cuda.is_available() else "cpu"
        except Exception:
            device = "cpu"
    kwargs = dict(device=device, disable_update=True, cache_dir=str(cache_dir))
    kwargs["model"] = sense if sense else (model_id or "iic/SenseVoiceSmall")
    if vad:
        kwargs["vad_model"] = vad
        kwargs["vad_kwargs"] = {"max_single_segment_time": 30000}
    return AutoModel(**kwargs)

def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--file", required=True)
    ap.add_argument("--out-txt", required=True)
    ap.add_argument("--model-dir", default=r"C:\_asr_models")
    ap.add_argument("--model-id", default="iic/SenseVoiceSmall")
    ap.add_argument("--ffmpeg", default="ffmpeg")
    ap.add_argument("--device", default="auto")
    ap.add_argument("--timestamps", action="store_true")
    args = ap.parse_args()

    cache_dir = Path(args.model_dir)
    os.environ["MODELSCOPE_CACHE"] = str(cache_dir)
    os.environ["HF_HOME"] = str(cache_dir / "hf")
    os.environ["MODELSCOPE_LOG_LEVEL"] = "ERROR"

    media = Path(args.file)
    tmp_wav = Path(args.out_txt).with_suffix(".asr_tmp.wav")
    try:
        t0 = time.monotonic()
        model = load_model(cache_dir, args.device, args.model_id)
        emit("INFO", f"模型加载完成 ({round(time.monotonic() - t0, 1)}s)")
        emit("ITEM", f"转写 {media.name}", status="processing")
        if not extract_audio(media, tmp_wav, args.ffmpeg):
            emit("ERROR", "音轨抽取失败（可能没有音轨）")
            return 2
        res = model.generate(
            input=str(tmp_wav),
            cache={},
            language="auto",
            use_itn=True,
            merge_vad=bool(getattr(model, "vad_model", None)),
            merge_length_threshold=20000,
        )
        lines = []
        for item in (res if isinstance(res, list) else [res]):
            text = clean_text(str(item.get("text", "")))
            if not text:
                continue
            if args.timestamps and isinstance(item.get("sentence_info"), list):
                for sent in item["sentence_info"]:
                    s = clean_text(str(sent.get("text", "")))
                    if s:
                        ms = int(sent.get("start", 0))
                        lines.append(f"[{ms // 60000:02d}:{ms // 1000 % 60:02d}] {s}")
            else:
                cur = ""
                for ch in text:
                    cur += ch
                    if ch in "。！？!?；;":
                        lines.append(cur.strip())
                        cur = ""
                    elif len(cur) >= 25 and ch in "，,、 ":
                        lines.append(cur.strip())
                        cur = ""
                if cur.strip():
                    lines.append(cur.strip())
        lines = [x for x in lines if x]
        if not lines:
            emit("ERROR", "未识别出有效人声")
            return 3
        Path(args.out_txt).write_text("\n".join(lines) + "\n", encoding="utf-8")
        emit("RESULT", "done", lines=len(lines))
        return 0
    except Exception as exc:
        emit("ERROR", str(exc))
        return 1
    finally:
        try:
            if tmp_wav.exists():
                tmp_wav.unlink()
        except OSError:
            pass

if __name__ == "__main__":
    for s in (sys.stdout, sys.stderr):
        rc = getattr(s, "reconfigure", None)
        if rc is not None:
            try:
                rc(encoding="utf-8", errors="replace")
            except Exception:
                pass
    raise SystemExit(main())
`

// ASRModelEnvStatus describes local FunASR SenseVoice-Small readiness.
type ASRModelEnvStatus struct {
	PythonPath          string `json:"pythonPath"`
	PythonVersion       string `json:"pythonVersion"`
	PythonOK            bool   `json:"pythonOK"`
	PythonVersionWarn   string `json:"pythonVersionWarn"`
	FunasrInstalled     bool   `json:"funasrInstalled"`
	ModelscopeInstalled bool   `json:"modelscopeInstalled"`
	TorchInstalled      bool   `json:"torchInstalled"`
	FbankBackendOK      bool   `json:"fbankBackendOK"`
	ModelDir            string `json:"modelDir"`
	ModelDirASCII       bool   `json:"modelDirASCII"`
	SenseVoiceFound     bool   `json:"senseVoiceFound"`
	SenseVoicePath      string `json:"senseVoicePath"`
	VADFound            bool   `json:"vadFound"`
	VADPath             string `json:"vadPath"`
	Ready               bool   `json:"ready"`
	Summary             string `json:"summary"`
}

func isASCIIPath(p string) bool {
	for _, r := range p {
		if r > unicode.MaxASCII {
			return false
		}
	}
	return true
}

func effectiveModelDir(configured string) string {
	d := strings.TrimSpace(configured)
	if d == "" {
		return DefaultModelScopeCache
	}
	return d
}

func findLocalModelDir(baseDir, slugDash, slugSlash string) string {
	cands := []string{
		filepath.Join(baseDir, "models", slugDash, "snapshots", "master"),
		filepath.Join(baseDir, "models", slugDash),
		filepath.Join(baseDir, "models", filepath.FromSlash(slugSlash)),
		filepath.Join(baseDir, slugDash),
		filepath.Join(baseDir, filepath.FromSlash(slugSlash)),
	}
	for _, c := range cands {
		if entries, err := os.ReadDir(c); err == nil && len(entries) > 0 {
			return c
		}
	}
	return ""
}

func probePythonCandidates(configured string) string {
	if p := strings.TrimSpace(configured); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
		if found, err := exec.LookPath(p); err == nil {
			return found
		}
	}
	// Prefer dedicated 3.10–3.12 envs if present.
	home, _ := os.UserHomeDir()
	extra := []string{
		filepath.Join(home, ".codex", "skill-envs", "funasr", "Scripts", "python.exe"),
		filepath.Join(home, ".codex", "skill-envs", "asr", "Scripts", "python.exe"),
		filepath.Join(home, "AppData", "Local", "Programs", "Python", "Python311", "python.exe"),
		filepath.Join(home, "AppData", "Local", "Programs", "Python", "Python312", "python.exe"),
		filepath.Join(home, "AppData", "Local", "Programs", "Python", "Python310", "python.exe"),
	}
	for _, c := range extra {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	for _, cand := range []string{"python", "python3", "py"} {
		if found, err := exec.LookPath(cand); err == nil {
			return found
		}
	}
	return ""
}

// DetectLocalASREnv inspects Python, funasr/modelscope/torch packages, and local model directories.
func DetectLocalASREnv(pythonPath, modelDir string) ASRModelEnvStatus {
	dir := effectiveModelDir(modelDir)
	st := ASRModelEnvStatus{
		ModelDir:      dir,
		ModelDirASCII: isASCIIPath(dir),
	}

	// Check model directories first (even if Python isn't configured yet).
	searchDirs := []string{dir}
	if !strings.EqualFold(filepath.Clean(dir), filepath.Clean(DefaultModelScopeCache)) {
		searchDirs = append(searchDirs, DefaultModelScopeCache)
	}
	for _, base := range searchDirs {
		if st.SenseVoicePath == "" {
			if hit := findLocalModelDir(base, "iic--SenseVoiceSmall", SenseVoiceRepoID); hit != "" {
				st.SenseVoiceFound = true
				st.SenseVoicePath = hit
			}
		}
		if st.VADPath == "" {
			if hit := findLocalModelDir(base, "iic--speech_fsmn_vad_zh-cn-16k-common-pytorch", VADRepoID); hit != "" {
				st.VADFound = true
				st.VADPath = hit
			}
		}
	}

	py := probePythonCandidates(pythonPath)
	if py == "" {
		st.Summary = "未检测到本机 Python 环境"
		return st
	}
	st.PythonPath = py
	st.PythonOK = true

	probeCode := `import importlib.util, json, sys; print(json.dumps({"ver": f"{sys.version_info[0]}.{sys.version_info[1]}.{sys.version_info[2]}", "major": sys.version_info[0], "minor": sys.version_info[1], "funasr": bool(importlib.util.find_spec("funasr")), "modelscope": bool(importlib.util.find_spec("modelscope")), "torch": bool(importlib.util.find_spec("torch")), "fbank": bool(importlib.util.find_spec("torchaudio") or importlib.util.find_spec("kaldi_native_fbank"))}))`
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, py, "-c", probeCode)
	procutil.HideWindow(cmd)
	cmd.Env = CleanPythonEnv(dir)
	out, err := cmd.Output()
	if err != nil {
		st.Summary = "Python 探测失败：" + err.Error()
		return st
	}
	var parsed struct {
		Ver        string `json:"ver"`
		Major      int    `json:"major"`
		Minor      int    `json:"minor"`
		FunASR     bool   `json:"funasr"`
		ModelScope bool   `json:"modelscope"`
		Torch      bool   `json:"torch"`
		Fbank      bool   `json:"fbank"`
	}
	if json.Unmarshal(bytes.TrimSpace(out), &parsed) == nil {
		st.PythonVersion = parsed.Ver
		st.FunasrInstalled = parsed.FunASR
		st.ModelscopeInstalled = parsed.ModelScope
		st.TorchInstalled = parsed.Torch
		st.FbankBackendOK = parsed.Fbank
		if parsed.Major == 3 && parsed.Minor >= 13 {
			st.PythonVersionWarn = fmt.Sprintf("检测到 Python %s；PyTorch/FunASR 在 Windows 上通常仅稳定支持 Python 3.10–3.12", parsed.Ver)
		}
	}

	st.Ready = st.PythonOK && st.FunasrInstalled && st.ModelscopeInstalled && st.FbankBackendOK && st.SenseVoiceFound
	switch {
	case st.Ready && st.VADFound:
		st.Summary = "本地 FunASR SenseVoice-Small + FSMN-VAD 自动切分已就绪，无需重复安装"
	case st.Ready:
		st.Summary = "SenseVoice-Small 已就绪（建议补装 FSMN-VAD 以增强自动切分）"
	case !st.FunasrInstalled || !st.ModelscopeInstalled:
		st.Summary = "缺少 Python 依赖（funasr / modelscope / kaldi-native-fbank），可点击一键国内源安装"
	case !st.FbankBackendOK:
		st.Summary = "缺少音频特征提取后端（kaldi-native-fbank / torchaudio），请点击一键国内源补装"
	case !st.SenseVoiceFound:
		st.Summary = "依赖已就绪，待从 ModelScope 国内源拉取 SenseVoice-Small 模型（约 280MB）"
	default:
		st.Summary = "本地环境未完成就绪"
	}
	return st
}

// WriteBuiltInRunner writes the self-contained FunASR Python script into dir and returns its path.
func WriteBuiltInRunner(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		dir = filepath.Join(os.TempDir(), "mochiclip-asr-runner")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	fp := filepath.Join(dir, "mochi_funasr_runner.py")
	if err := os.WriteFile(fp, []byte(builtInFunASRRunnerPy), 0o644); err != nil {
		return "", err
	}
	return fp, nil
}

// InstallLocalASREnv installs missing funasr/modelscope via Tsinghua/Aliyun PyPI mirrors and
// downloads iic/SenseVoiceSmall + FSMN-VAD via ModelScope China direct into modelDir.
func InstallLocalASREnv(ctx context.Context, pythonPath, modelDir string, onProgress func(pct int, msg string)) (ASRModelEnvStatus, error) {
	st := DetectLocalASREnv(pythonPath, modelDir)
	if st.Ready && st.VADFound {
		reportProgress(onProgress, 100, "本地模型与依赖已就绪，无需重复安装")
		return st, nil
	}
	if !st.PythonOK || st.PythonPath == "" {
		return st, errors.New("未检测到 Python 环境，请先安装 Python 3.11/3.12 并在设置中指定 python.exe")
	}
	dir := effectiveModelDir(modelDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return st, fmt.Errorf("创建模型目录失败 (%s): %w", dir, err)
	}
	env := CleanPythonEnv(dir)

	// Step 1: Install Python deps via Tsinghua / Aliyun mirror only if missing.
	var missingPkgs []string
	if !st.FunasrInstalled {
		missingPkgs = append(missingPkgs, "funasr")
	}
	if !st.ModelscopeInstalled {
		missingPkgs = append(missingPkgs, "modelscope")
	}
	if !st.FbankBackendOK {
		missingPkgs = append(missingPkgs, "kaldi-native-fbank")
	}
	if len(missingPkgs) > 0 {
		reportProgress(onProgress, 10, fmt.Sprintf("正在使用清华国内源安装 %s …", strings.Join(missingPkgs, "、")))
		installed := false
		var lastErr string
		for _, mirror := range []string{PipMirrorTsinghua, PipMirrorAliyun} {
			args := append([]string{"-m", "pip", "install", "-U", "-i", mirror, "--trusted-host", mirrorHost(mirror)}, missingPkgs...)
			cmd := exec.CommandContext(ctx, st.PythonPath, args...)
			procutil.HideWindow(cmd)
			cmd.Env = env
			var out bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &out
			if err := cmd.Run(); err == nil {
				installed = true
				break
			} else {
				lastErr = tailStr(out.String(), 360) + " (" + err.Error() + ")"
				reportProgress(onProgress, 20, "清华源失败，自动切换阿里云镜像重试…")
			}
		}
		if !installed {
			hint := ""
			if st.PythonVersionWarn != "" {
				hint = "；提示：" + st.PythonVersionWarn
			}
			return DetectLocalASREnv(st.PythonPath, dir), fmt.Errorf("依赖安装失败：%s%s", lastErr, hint)
		}
		reportProgress(onProgress, 45, "Python 依赖安装完成")
	} else {
		reportProgress(onProgress, 45, "检测到 funasr / modelscope 已安装，跳过依赖安装")
	}

	// Step 2: Pull missing models directly from ModelScope (China mainland direct).
	if !st.SenseVoiceFound {
		reportProgress(onProgress, 55, "正在从 ModelScope 国内源拉取 SenseVoice-Small（约 280MB）…")
		if err := downloadModelScope(ctx, st.PythonPath, env, SenseVoiceRepoID, dir, func(msg string) {
			reportProgress(onProgress, 68, msg)
		}); err != nil {
			return DetectLocalASREnv(st.PythonPath, dir), fmt.Errorf("下载 SenseVoice-Small 失败：%w", err)
		}
	}
	if !st.VADFound {
		reportProgress(onProgress, 82, "正在拉取 FSMN-VAD 语音活动自动切分模型…")
		if err := downloadModelScope(ctx, st.PythonPath, env, VADRepoID, dir, func(msg string) {
			reportProgress(onProgress, 90, msg)
		}); err != nil {
			// Non-fatal: SenseVoiceSmall still works without VAD.
			reportProgress(onProgress, 92, "FSMN-VAD 下载跳过："+err.Error())
		}
	}

	finalSt := DetectLocalASREnv(st.PythonPath, dir)
	if !finalSt.Ready {
		return finalSt, errors.New("安装流程已执行，但未检测到完整模型文件：" + finalSt.Summary)
	}
	reportProgress(onProgress, 100, "本地语音识别模型安装并校验完成")
	return finalSt, nil
}

func mirrorHost(u string) string {
	s := strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		s = s[:idx]
	}
	return s
}

func downloadModelScope(ctx context.Context, py string, env []string, repoID, cacheDir string, onLine func(string)) error {
	script := fmt.Sprintf(`from modelscope.hub.snapshot_download import snapshot_download; p = snapshot_download(%q, cache_dir=%q); print("DOWNLOADED:", p, flush=True)`, repoID, cacheDir)
	cmd := exec.CommandContext(ctx, py, "-c", script)
	procutil.HideWindow(cmd)
	cmd.Env = env
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && onLine != nil {
			onLine(tailStr(line, 100))
		}
	}
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("%w %s", err, tailStr(stderr.String(), 280))
	}
	return nil
}

func tailStr(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[len(s)-maxLen:]
}

func parseVersionMajorMinor(ver string) (int, int) {
	parts := strings.Split(strings.TrimSpace(ver), ".")
	if len(parts) < 2 {
		return 0, 0
	}
	maj, _ := strconv.Atoi(parts[0])
	min, _ := strconv.Atoi(parts[1])
	return maj, min
}
