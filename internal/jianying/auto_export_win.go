//go:build windows

package jianying

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/windows/registry"
)

var versionDirRe = regexp.MustCompile(`^\d+\.\d+\.\d+(\.\d+)?$`)

// DetectJianyingExe locates JianyingPro.exe using HKCU registry first, then common paths.
func DetectJianyingExe() string {
	// 1. Registry: HKCU\Software\Bytedance\JianyingPro
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Bytedance\JianyingPro`, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		installDir, _, _ := k.GetStringValue("installDir")
		ver, _, _ := k.GetStringValue("ver")
		installDir = strings.TrimSpace(installDir)
		ver = strings.TrimSpace(ver)
		if installDir != "" {
			if ver != "" {
				cand := filepath.Join(installDir, ver, "JianyingPro.exe")
				if fileExistsWin(cand) {
					return cand
				}
			}
			if latest := findLatestExeInApps(installDir); latest != "" {
				return latest
			}
			cand := filepath.Join(installDir, "JianyingPro.exe")
			if fileExistsWin(cand) {
				return cand
			}
		}
	}

	// 2. Common install roots
	localApp := os.Getenv("LOCALAPPDATA")
	roots := []string{
		filepath.Join(localApp, "JianyingPro", "Apps"),
		`D:\Bytedance\JianyingPro\Apps`,
		`C:\Program Files\JianyingPro\Apps`,
	}
	for _, r := range roots {
		if latest := findLatestExeInApps(r); latest != "" {
			return latest
		}
		cand := filepath.Join(r, "JianyingPro.exe")
		if fileExistsWin(cand) {
			return cand
		}
	}
	return ""
}

func findLatestExeInApps(appsDir string) string {
	entries, err := os.ReadDir(appsDir)
	if err != nil {
		return ""
	}
	var vers []string
	for _, e := range entries {
		if e.IsDir() && versionDirRe.MatchString(e.Name()) {
			cand := filepath.Join(appsDir, e.Name(), "JianyingPro.exe")
			if fileExistsWin(cand) {
				vers = append(vers, e.Name())
			}
		}
	}
	if len(vers) == 0 {
		return ""
	}
	sort.Slice(vers, func(i, j int) bool {
		return compareVersionDesc(vers[i], vers[j])
	})
	return filepath.Join(appsDir, vers[0], "JianyingPro.exe")
}

func compareVersionDesc(a, b string) bool {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] == pb[i] {
			continue
		}
		var na, nb int
		fmt.Sscanf(pa[i], "%d", &na)
		fmt.Sscanf(pb[i], "%d", &nb)
		return na > nb
	}
	return len(pa) > len(pb)
}

func fileExistsWin(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

type psExportEvent struct {
	Type        string `json:"type"`
	Message     string `json:"message,omitempty"`
	OutputPath  string `json:"outputPath,omitempty"`
	ExportDir   string `json:"exportDir,omitempty"`
	DurationSec float64 `json:"durationSec,omitempty"`
	FileSize    int64  `json:"fileSize,omitempty"`
}

// AutoExportDraft drives Jianying Pro 11.x (and 10.x/6.x) on Windows 10/11 using
// Win32 window/input APIs + native Windows.Media.Ocr (2x upscale for cyan buttons),
// bypassing disabled Qt accessibility trees.
func AutoExportDraft(ctx context.Context, req AutoExportRequest) (*AutoExportResult, error) {
	started := time.Now()
	draftName := strings.TrimSpace(req.DraftName)
	if draftName == "" && strings.TrimSpace(req.DraftPath) != "" {
		draftName = filepath.Base(strings.TrimRight(req.DraftPath, `\/`))
	}
	if draftName == "" {
		return nil, errors.New("草稿名称不能为空")
	}
	exe := strings.TrimSpace(req.JianyingExe)
	if exe == "" {
		exe = DetectJianyingExe()
	}
	if exe == "" || !fileExistsWin(exe) {
		return nil, errors.New("未检测到 JianyingPro.exe 安装路径")
	}
	timeoutSec := req.TimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	if timeoutSec < 30 {
		timeoutSec = 30
	}
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec+60)*time.Second)
	defer cancel()

	outDir := strings.TrimSpace(req.OutputDir)
	if outDir != "" {
		_ = os.MkdirAll(outDir, 0o755)
	}
	debugDir := strings.TrimSpace(req.DebugDir)
	if debugDir != "" {
		_ = os.MkdirAll(debugDir, 0o755)
	}

	tmpDir, err := os.MkdirTemp("", "mochi-jyexport-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	// Windows PowerShell 5.1 reads .ps1 files without a UTF-8 BOM as system ANSI (GBK),
	// which corrupts Chinese string literals and quotes. Always write UTF-8 with BOM.
	psContent := append([]byte{0xEF, 0xBB, 0xBF}, []byte(jianyingAutoExportPS)...)
	scriptPath := filepath.Join(tmpDir, "export.ps1")
	if err := os.WriteFile(scriptPath, psContent, 0o600); err != nil {
		return nil, err
	}

	cfg := map[string]any{
		"draftName":   draftName,
		"outputDir":   outDir,
		"outputName":  strings.TrimSpace(req.OutputName),
		"jianyingExe": exe,
		"timeoutSec":  timeoutSec,
		"returnHome":  req.ReturnHome,
		"dryRun":      req.DryRun,
		"debugDir":    debugDir,
		"ffprobePath": strings.TrimSpace(req.FFprobePath),
	}
	cfgBytes, _ := json.Marshal(cfg)
	cfgPath := filepath.Join(tmpDir, "config.json")
	if err := os.WriteFile(cfgPath, cfgBytes, 0o600); err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(runCtx, "powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath, "-ConfigPath", cfgPath)
	hideWindow(cmd)

	// Guard: prevent PowerShell from stalling on empty inherited stdin.
	cmd.Stdin = nil

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动导出辅助进程失败: %w", err)
	}

	res := &AutoExportResult{
		DraftName: draftName,
		DryRun:    req.DryRun,
		Steps:     []string{},
	}
	var lastErr string
	scan := bufio.NewScanner(stdout)
	scan.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if strings.HasPrefix(line, "EVENT:") {
			raw := strings.TrimPrefix(line, "EVENT:")
			var ev psExportEvent
			if json.Unmarshal([]byte(raw), &ev) == nil {
				switch ev.Type {
				case "step":
					if ev.Message != "" {
						res.Steps = append(res.Steps, ev.Message)
					}
				case "export_dir":
					if ev.ExportDir != "" {
						res.ExportDir = ev.ExportDir
					}
				case "done":
					res.OutputPath = ev.OutputPath
					if ev.ExportDir != "" {
						res.ExportDir = ev.ExportDir
					}
					res.FileSize = ev.FileSize
					res.DurationSec = ev.DurationSec
				case "error":
					lastErr = ev.Message
				}
			}
		} else if line != "" {
			res.Steps = append(res.Steps, line)
		}
	}
	errOutBytes, _ := io.ReadAll(io.LimitReader(stderr, 8192))
	waitErr := cmd.Wait()
	res.ElapsedSec = float64(time.Since(started).Milliseconds()) / 1000.0

	if lastErr != "" {
		return res, errors.New(lastErr)
	}
	if waitErr != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return res, fmt.Errorf("剪映自动导出超时（%ds）", timeoutSec)
		}
		errTxt := strings.TrimSpace(string(errOutBytes))
		if utf8.RuneCountInString(errTxt) > 400 {
			errTxt = string([]rune(errTxt)[:400])
		}
		if errTxt != "" {
			return res, fmt.Errorf("剪映自动导出失败: %s", errTxt)
		}
		return res, fmt.Errorf("剪映自动导出失败: %w", waitErr)
	}

	if !req.DryRun {
		if res.OutputPath == "" || !fileExistsWin(res.OutputPath) {
			return res, errors.New("未检测到导出完成的 MP4 文件，请在剪映导出弹窗确认默认输出目录")
		}
		// Move into OutputDir when caller requested a different directory
		if outDir != "" {
			curDir := filepath.Clean(filepath.Dir(res.OutputPath))
			wantDir := filepath.Clean(outDir)
			if !strings.EqualFold(curDir, wantDir) {
				targetName := filepath.Base(res.OutputPath)
				if n := strings.TrimSpace(req.OutputName); n != "" {
					ext := filepath.Ext(res.OutputPath)
					if ext == "" {
						ext = ".mp4"
					}
					if !strings.HasSuffix(strings.ToLower(n), strings.ToLower(ext)) {
						n += ext
					}
					targetName = sanitizeFilename(n)
				}
				dest := filepath.Join(wantDir, targetName)
				if moveErr := moveFileWin(res.OutputPath, dest); moveErr == nil {
					res.OutputPath = dest
				}
			}
		}
		if info, sErr := os.Stat(res.OutputPath); sErr == nil {
			res.FileSize = info.Size()
		}
	}
	return res, nil
}

func sanitizeFilename(name string) string {
	for _, bad := range []string{`\`, `/`, `:`, `*`, `?`, `"`, `<`, `>`, `|`} {
		name = strings.ReplaceAll(name, bad, "_")
	}
	return strings.TrimSpace(name)
}

func moveFileWin(src, dst string) error {
	if strings.EqualFold(filepath.Clean(src), filepath.Clean(dst)) {
		return nil
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	in.Close()
	_ = os.Remove(src)
	return nil
}

const jianyingAutoExportPS = `param([Parameter(Mandatory=$true)][string]$ConfigPath)
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8

function Emit([string]$type, [hashtable]$extra = @{}) {
    $obj = @{ type = $type }
    foreach ($k in $extra.Keys) { $obj[$k] = $extra[$k] }
    $json = $obj | ConvertTo-Json -Compress -Depth 4
    [Console]::Out.WriteLine("EVENT:$json")
    [Console]::Out.Flush()
}

try {
    $cfg = Get-Content -Path $ConfigPath -Raw -Encoding UTF8 | ConvertFrom-Json
    $draftName   = [string]$cfg.draftName
    $outputDir   = [string]$cfg.outputDir
    $outputName  = [string]$cfg.outputName
    $exe         = [string]$cfg.jianyingExe
    $timeoutSec  = [int]$cfg.timeoutSec
    $returnHome  = [bool]$cfg.returnHome
    $dryRun      = [bool]$cfg.dryRun
    $debugDir    = [string]$cfg.debugDir
    if ($timeoutSec -lt 30) { $timeoutSec = 300 }

    Add-Type -AssemblyName System.Drawing
    Add-Type -AssemblyName System.Runtime.WindowsRuntime
    Add-Type -AssemblyName UIAutomationClient
    Add-Type -AssemblyName System.Windows.Forms

$src = @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;

public class MochiJyWin {
    [DllImport("user32.dll")] public static extern bool SetProcessDpiAwarenessContext(IntPtr dpiContext);
    [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
    [DllImport("user32.dll")] public static extern bool EnumWindows(EnumWindowsProc lpEnumFunc, IntPtr lParam);
    public delegate bool EnumWindowsProc(IntPtr hWnd, IntPtr lParam);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hWnd, out uint lpdwProcessId);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hWnd, IntPtr lpdwProcessId);
    [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hWnd);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetWindowText(IntPtr hWnd, StringBuilder lpString, int nMaxCount);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetClassName(IntPtr hWnd, StringBuilder lpClassName, int nMaxCount);
    [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hWnd, out RECT lpRect);
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
    [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr hWnd, int nCmdShow);
    [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr hWnd, IntPtr hdcBlt, uint nFlags);
    [DllImport("user32.dll")] public static extern bool SetCursorPos(int X, int Y);
    [DllImport("user32.dll")] public static extern void mouse_event(uint dwFlags, int dx, int dy, uint dwData, UIntPtr dwExtraInfo);
    [DllImport("user32.dll")] public static extern void keybd_event(byte bVk, byte bScan, uint dwFlags, UIntPtr dwExtraInfo);
    [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hWnd, IntPtr hWndInsertAfter, int X, int Y, int cx, int cy, uint uFlags);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("kernel32.dll")] public static extern uint GetCurrentThreadId();
    [DllImport("user32.dll")] public static extern bool AttachThreadInput(uint idAttach, uint idAttachTo, bool fAttach);
    [DllImport("user32.dll")] public static extern uint SendInput(uint nInputs, INPUT[] pInputs, int cbSize);

    [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left, Top, Right, Bottom; }
    [StructLayout(LayoutKind.Sequential)] public struct KEYBDINPUT { public ushort wVk; public ushort wScan; public uint dwFlags; public uint time; public UIntPtr dwExtraInfo; }
    [StructLayout(LayoutKind.Explicit)]   public struct INPUTUNION { [FieldOffset(0)] public KEYBDINPUT ki; }
    [StructLayout(LayoutKind.Sequential)] public struct INPUT { public uint type; public INPUTUNION u; }

    public static readonly IntPtr HWND_TOPMOST   = new IntPtr(-1);
    public static readonly IntPtr HWND_NOTOPMOST = new IntPtr(-2);
    public const uint SWP_NOMOVE = 0x0002;
    public const uint SWP_NOSIZE = 0x0001;
    public const uint MOUSEEVENTF_LEFTDOWN = 0x0002;
    public const uint MOUSEEVENTF_LEFTUP   = 0x0004;
    public const uint KEYEVENTF_KEYUP      = 0x0002;

    public static void InitDPI() {
        try { SetProcessDpiAwarenessContext(new IntPtr(-4)); }
        catch { try { SetProcessDPIAware(); } catch {} }
    }

    public static List<IntPtr> TopmostHwnds = new List<IntPtr>();

    public static bool ForceForeground(IntPtr hWnd) {
        if (!TopmostHwnds.Contains(hWnd)) TopmostHwnds.Add(hWnd);
        for (int i = 0; i < 4; i++) {
            ShowWindow(hWnd, 9);
            SetWindowPos(hWnd, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE | SWP_NOSIZE);
            IntPtr fg = GetForegroundWindow();
            if (fg == hWnd) return true;
            uint curTid = GetCurrentThreadId();
            uint fgTid = GetWindowThreadProcessId(fg, IntPtr.Zero);
            uint tgtTid = GetWindowThreadProcessId(hWnd, IntPtr.Zero);
            if (fgTid != 0 && fgTid != curTid) AttachThreadInput(curTid, fgTid, true);
            if (tgtTid != 0 && tgtTid != curTid) AttachThreadInput(curTid, tgtTid, true);
            keybd_event(0x12, 0, 0, UIntPtr.Zero);
            keybd_event(0x12, 0, KEYEVENTF_KEYUP, UIntPtr.Zero);
            SetForegroundWindow(hWnd);
            if (tgtTid != 0 && tgtTid != curTid) AttachThreadInput(curTid, tgtTid, false);
            if (fgTid != 0 && fgTid != curTid) AttachThreadInput(curTid, fgTid, false);
            System.Threading.Thread.Sleep(180);
            if (GetForegroundWindow() == hWnd) return true;
        }
        return GetForegroundWindow() == hWnd;
    }

    public static void ReleaseAllTopmost() {
        foreach (var h in TopmostHwnds) {
            try { SetWindowPos(h, HWND_NOTOPMOST, 0, 0, 0, 0, SWP_NOMOVE | SWP_NOSIZE); } catch {}
        }
        TopmostHwnds.Clear();
    }

    public static void ClickAt(int x, int y) {
        SetCursorPos(x, y);
        System.Threading.Thread.Sleep(80);
        mouse_event(MOUSEEVENTF_LEFTDOWN, 0, 0, 0, UIntPtr.Zero);
        System.Threading.Thread.Sleep(45);
        mouse_event(MOUSEEVENTF_LEFTUP, 0, 0, 0, UIntPtr.Zero);
    }

    public static void SendCtrlKey(byte vk) {
        keybd_event(0x11, 0, 0, UIntPtr.Zero);
        System.Threading.Thread.Sleep(40);
        keybd_event(vk, 0, 0, UIntPtr.Zero);
        System.Threading.Thread.Sleep(40);
        keybd_event(vk, 0, KEYEVENTF_KEYUP, UIntPtr.Zero);
        System.Threading.Thread.Sleep(40);
        keybd_event(0x11, 0, KEYEVENTF_KEYUP, UIntPtr.Zero);
    }

    public static void SendKey(byte vk) {
        keybd_event(vk, 0, 0, UIntPtr.Zero);
        System.Threading.Thread.Sleep(40);
        keybd_event(vk, 0, KEYEVENTF_KEYUP, UIntPtr.Zero);
    }

    public static void ReleaseTopmost(IntPtr hWnd) {
        SetWindowPos(hWnd, HWND_NOTOPMOST, 0, 0, 0, 0, SWP_NOMOVE | SWP_NOSIZE);
    }

    public static List<Tuple<IntPtr, uint, string, string, RECT>> FindByPids(HashSet<uint> pids) {
        var list = new List<Tuple<IntPtr, uint, string, string, RECT>>();
        EnumWindows((hWnd, lParam) => {
            if (!IsWindowVisible(hWnd)) return true;
            uint pid;
            GetWindowThreadProcessId(hWnd, out pid);
            if (!pids.Contains(pid)) return true;
            var tb = new StringBuilder(512);
            GetWindowText(hWnd, tb, tb.Capacity);
            var cb = new StringBuilder(256);
            GetClassName(hWnd, cb, cb.Capacity);
            RECT r;
            GetWindowRect(hWnd, out r);
            int w = r.Right - r.Left, h = r.Bottom - r.Top;
            if (w >= 180 && h >= 100) list.Add(Tuple.Create(hWnd, pid, tb.ToString(), cb.ToString(), r));
            return true;
        }, IntPtr.Zero);
        return list;
    }
}
'@
    Add-Type -TypeDefinition $src
    [MochiJyWin]::InitDPI()

    # WinRT OCR setup (Win10/11 built-in, zero external dependencies)
    $null = [Windows.Storage.StorageFile, Windows.Storage, ContentType=WindowsRuntime]
    $null = [Windows.Graphics.Imaging.BitmapDecoder, Windows.Graphics.Imaging, ContentType=WindowsRuntime]
    $null = [Windows.Media.Ocr.OcrEngine, Windows.Foundation, ContentType=WindowsRuntime]
    $null = [Windows.Globalization.Language, Windows.Globalization, ContentType=WindowsRuntime]
    $asTask = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object {
        $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation' + [char]96 + '1'
    })[0]
    function Await-Op($op, $type) {
        $task = $asTask.MakeGenericMethod($type).Invoke($null, @($op))
        $task.Wait()
        return $task.Result
    }
    $engine = $null
    foreach ($tag in @("zh-Hans-CN", "zh-Hans", "zh-CN")) {
        try {
            $lang = New-Object Windows.Globalization.Language($tag)
            $e = [Windows.Media.Ocr.OcrEngine]::TryCreateFromLanguage($lang)
            if ($null -ne $e) { $engine = $e; break }
        } catch {}
    }
    if ($null -eq $engine) {
        $engine = [Windows.Media.Ocr.OcrEngine]::TryCreateFromUserProfileLanguages()
    }
    if ($null -eq $engine) {
        throw "当前系统未安装 Windows 中文 OCR 语言包，请在系统设置-语言中添加中文(简体) OCR 支持"
    }

    $workTmp = [System.IO.Path]::Combine([System.IO.Path]::GetTempPath(), "mochi_jy_ocr_" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Path $workTmp -Force | Out-Null

    function Get-UiaClass($hwnd) {
        try {
            $el = [System.Windows.Automation.AutomationElement]::FromHandle($hwnd)
            return [string]$el.Current.ClassName
        } catch { return "" }
    }

    function Get-JyWindows {
        $procs = Get-Process JianyingPro -ErrorAction SilentlyContinue
        if (-not $procs) { return @() }
        $pids = New-Object 'System.Collections.Generic.HashSet[uint32]'
        foreach ($p in $procs) { [void]$pids.Add([uint32]$p.Id) }
        $raw = [MochiJyWin]::FindByPids($pids)
        $out = @()
        foreach ($w in $raw) {
            $r = $w.Item5
            $out += [PSCustomObject]@{
                Hwnd   = $w.Item1
                Title  = $w.Item3
                WinCls = $w.Item4
                UiaCls = (Get-UiaClass $w.Item1)
                Rect   = $r
                W      = ($r.Right - $r.Left)
                H      = ($r.Bottom - $r.Top)
            }
        }
        return $out
    }

    function Capture-Ocr($win, [string]$tag, [int]$scale = 1, [bool]$useScreen = $false, [int]$cropX = 0, [int]$cropY = 0, [int]$cropW = 0, [int]$cropH = 0) {
        $r = $win.Rect
        $wPx = $win.W; $hPx = $win.H
        if ($wPx -le 10 -or $hPx -le 10) { return @() }
        $bmp = New-Object System.Drawing.Bitmap($wPx, $hPx)
        $g = [System.Drawing.Graphics]::FromImage($bmp)
        if ($useScreen) {
            $sx = [Math]::Max(0, $r.Left)
            $sy = [Math]::Max(0, $r.Top)
            $g.CopyFromScreen($sx, $sy, ($sx - $r.Left), ($sy - $r.Top), (New-Object System.Drawing.Size($wPx, $hPx)))
        } else {
            $hdc = $g.GetHdc()
            $ok = [MochiJyWin]::PrintWindow($win.Hwnd, $hdc, 2)
            $g.ReleaseHdc($hdc)
            if (-not $ok) {
                $sx = [Math]::Max(0, $r.Left)
                $sy = [Math]::Max(0, $r.Top)
                $g.CopyFromScreen($sx, $sy, ($sx - $r.Left), ($sy - $r.Top), (New-Object System.Drawing.Size($wPx, $hPx)))
            }
        }
        $g.Dispose()

        $offX = 0; $offY = 0
        $srcBmp = $bmp
        if ($cropW -gt 0 -and $cropH -gt 0) {
            $cx0 = [Math]::Max(0, [Math]::Min($wPx - 1, $cropX))
            $cy0 = [Math]::Max(0, [Math]::Min($hPx - 1, $cropY))
            $cw0 = [Math]::Min($cropW, $wPx - $cx0)
            $ch0 = [Math]::Min($cropH, $hPx - $cy0)
            if ($cw0 -gt 10 -and $ch0 -gt 10) {
                $rectCrop = New-Object System.Drawing.Rectangle($cx0, $cy0, $cw0, $ch0)
                $srcBmp = $bmp.Clone($rectCrop, $bmp.PixelFormat)
                $offX = $cx0; $offY = $cy0
            }
        }

        if ($debugDir) {
            $dbgPng = Join-Path $debugDir ("jy_$tag.png")
            $srcBmp.Save($dbgPng, [System.Drawing.Imaging.ImageFormat]::Png)
        }

        $ocrBmp = $srcBmp
        if ($scale -gt 1) {
            $ocrBmp = New-Object System.Drawing.Bitmap(($srcBmp.Width * $scale), ($srcBmp.Height * $scale))
            $sg = [System.Drawing.Graphics]::FromImage($ocrBmp)
            $sg.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
            $sg.DrawImage($srcBmp, 0, 0, $ocrBmp.Width, $ocrBmp.Height)
            $sg.Dispose()
        }
        $ocrPng = Join-Path $workTmp ("ocr_$tag.png")
        $ocrBmp.Save($ocrPng, [System.Drawing.Imaging.ImageFormat]::Png)
        if ($ocrBmp -ne $srcBmp) { $ocrBmp.Dispose() }
        if ($srcBmp -ne $bmp) { $srcBmp.Dispose() }
        $bmp.Dispose()

        $sf = Await-Op ([Windows.Storage.StorageFile]::GetFileFromPathAsync($ocrPng)) ([Windows.Storage.StorageFile])
        $stream = Await-Op ($sf.OpenAsync([Windows.Storage.FileAccessMode]::Read)) ([Windows.Storage.Streams.IRandomAccessStream])
        $decoder = Await-Op ([Windows.Graphics.Imaging.BitmapDecoder]::CreateAsync($stream)) ([Windows.Graphics.Imaging.BitmapDecoder])
        $softBmp = Await-Op ($decoder.GetSoftwareBitmapAsync()) ([Windows.Graphics.Imaging.SoftwareBitmap])
        $ocrRes = Await-Op ($engine.RecognizeAsync($softBmp)) ([Windows.Media.Ocr.OcrResult])
        $stream.Dispose()

        $items = @()
        foreach ($line in $ocrRes.Lines) {
            $minX = 99999; $minY = 99999; $maxX = 0; $maxY = 0
            foreach ($wd in $line.Words) {
                $br = $wd.BoundingRect
                if ($br.X -lt $minX) { $minX = $br.X }
                if ($br.Y -lt $minY) { $minY = $br.Y }
                if (($br.X + $br.Width) -gt $maxX) { $maxX = $br.X + $br.Width }
                if (($br.Y + $br.Height) -gt $maxY) { $maxY = $br.Y + $br.Height }
            }
            $text = ($line.Text -replace '\s+', '')
            if (-not $text) { continue }
            $rx = $offX + [int](($minX + $maxX) / (2.0 * $scale))
            $ry = $offY + [int](($minY + $maxY) / (2.0 * $scale))
            $items += [PSCustomObject]@{ Text = $text; X = ($r.Left + $rx); Y = ($r.Top + $ry); RelX = $rx; RelY = $ry }
        }
        return $items
    }

    # Finds the centroid of the largest bright-cyan button (Jianying primary CTA, e.g. "导出" / "仍要继续").
    # Immune to white-on-cyan OCR glitches and ignores small cyan notification dots.
    function Find-CyanButton($win, [string]$tag, [int]$rx0, [int]$ry0, [int]$rx1, [int]$ry1, [int]$minPixels = 800, [bool]$useScreen = $true) {
        $wPx = $win.W; $hPx = $win.H
        $x0 = [Math]::Max(0, $rx0); $y0 = [Math]::Max(0, $ry0)
        $x1 = [Math]::Min($wPx - 1, $rx1); $y1 = [Math]::Min($hPx - 1, $ry1)
        $cw = $x1 - $x0; $ch = $y1 - $y0
        if ($cw -lt 20 -or $ch -lt 16) { return $null }
        $bmp = New-Object System.Drawing.Bitmap($cw, $ch)
        $g = [System.Drawing.Graphics]::FromImage($bmp)
        if ($useScreen) {
            $g.CopyFromScreen(($win.Rect.Left + $x0), ($win.Rect.Top + $y0), 0, 0, (New-Object System.Drawing.Size($cw, $ch)))
        } else {
            $full = New-Object System.Drawing.Bitmap($wPx, $hPx)
            $fg = [System.Drawing.Graphics]::FromImage($full)
            $hdc = $fg.GetHdc()
            [void][MochiJyWin]::PrintWindow($win.Hwnd, $hdc, 2)
            $fg.ReleaseHdc($hdc)
            $fg.Dispose()
            $g.DrawImage($full, (New-Object System.Drawing.Rectangle(0, 0, $cw, $ch)), (New-Object System.Drawing.Rectangle($x0, $y0, $cw, $ch)), [System.Drawing.GraphicsUnit]::Pixel)
            $full.Dispose()
        }
        $g.Dispose()
        if ($debugDir) { $bmp.Save((Join-Path $debugDir "jy_cyan_$tag.png"), [System.Drawing.Imaging.ImageFormat]::Png) }

        # Sample at step=2 for speed (~1-3ms); find dense horizontal cyan band
        $step = 2
        $cols = New-Object 'int[]' ([int]($cw / $step) + 1)
        $rowMin = New-Object 'int[]' ([int]($cw / $step) + 1)
        $rowMax = New-Object 'int[]' ([int]($cw / $step) + 1)
        for ($i = 0; $i -lt $cols.Length; $i++) { $rowMin[$i] = 999999; $rowMax[$i] = -1 }
        $totalCyan = 0
        for ($yy = 0; $yy -lt $ch; $yy += $step) {
            for ($xx = 0; $xx -lt $cw; $xx += $step) {
                $px = $bmp.GetPixel($xx, $yy)
                if ($px.R -lt 85 -and $px.G -gt 150 -and $px.B -gt 150 -and ($px.G - $px.R) -gt 80 -and ($px.B - $px.R) -gt 75) {
                    $ci = [int]($xx / $step)
                    $cols[$ci]++
                    if ($yy -lt $rowMin[$ci]) { $rowMin[$ci] = $yy }
                    if ($yy -gt $rowMax[$ci]) { $rowMax[$ci] = $yy }
                    $totalCyan++
                }
            }
        }
        $bmp.Dispose()
        if (($totalCyan * $step * $step) -lt $minPixels) { return $null }

        # Pick the widest contiguous horizontal cyan run (ignores 15px notification dot!)
        $bestStart = -1; $bestEnd = -1; $bestCount = 0
        $curStart = -1; $curCount = 0
        for ($ci = 0; $ci -lt $cols.Length; $ci++) {
            if ($cols[$ci] -ge 3) {
                if ($curStart -eq -1) { $curStart = $ci; $curCount = 0 }
                $curCount += $cols[$ci]
            } else {
                if ($curStart -ne -1) {
                    if ($curCount -gt $bestCount) { $bestCount = $curCount; $bestStart = $curStart; $bestEnd = $ci - 1 }
                    $curStart = -1; $curCount = 0
                }
            }
        }
        if ($curStart -ne -1 -and $curCount -gt $bestCount) {
            $bestCount = $curCount; $bestStart = $curStart; $bestEnd = $cols.Length - 1
        }
        if ($bestStart -eq -1 -or ($bestCount * $step * $step) -lt $minPixels) { return $null }
        $minY = 999999; $maxY = -1
        for ($ci = $bestStart; $ci -le $bestEnd; $ci++) {
            if ($rowMin[$ci] -lt $minY) { $minY = $rowMin[$ci] }
            if ($rowMax[$ci] -gt $maxY) { $maxY = $rowMax[$ci] }
        }
        $relX = $x0 + [int](($bestStart + $bestEnd) * $step / 2)
        $relY = $y0 + [int](($minY + $maxY) / 2)
        return [PSCustomObject]@{ X = ($win.Rect.Left + $relX); Y = ($win.Rect.Top + $relY); RelX = $relX; RelY = $relY; Pixels = ($bestCount * $step * $step) }
    }

    function Dismiss-Alerts($wins) {
        $handled = $false
        foreach ($w in $wins) {
            if ($w.UiaCls -like "*LVAlertDialog*") {
                $di = Capture-Ocr $w "alert" 2 $false
                $joined = ($di | ForEach-Object { $_.Text }) -join " "
                Emit "step" @{ message = "检测到剪映弹窗：$joined" }
                $btn = $di | Where-Object { $_.Text -match "仍要继续|继续|确定|知道了|忽略|跳过|好的" } | Select-Object -First 1
                [void][MochiJyWin]::ForceForeground($w.Hwnd)
                Start-Sleep -Milliseconds 120
                if ($btn) {
                    Emit "step" @{ message = "自动点击弹窗按钮：$($btn.Text)" }
                    [MochiJyWin]::ClickAt($btn.X, $btn.Y)
                } elseif ($joined -match "磁盘空间|环境检测|提示") {
                    $bx = [int]($w.Rect.Left + $w.W * 0.28)
                    $by = [int]($w.Rect.Top + $w.H * 0.87)
                    Emit "step" @{ message = "使用弹窗主按钮坐标兜底点击" }
                    [MochiJyWin]::ClickAt($bx, $by)
                } else {
                    [MochiJyWin]::SendKey(0x1B)
                }
                $handled = $true
                Start-Sleep -Milliseconds 800
            }
        }
        return $handled
    }

    # Check free disk space warning on C:
    try {
        $cFree = [Math]::Round((Get-PSDrive C).Free / 1GB, 2)
        if ($cFree -lt 2) {
            Emit "step" @{ message = "警告：C 盘剩余空间仅 ${cFree} GB，请确保剪映导出目录在 D/E 盘" }
        }
    } catch {}

    # Step 1: Ensure Jianying is running
    $wins = Get-JyWindows
    $big = $wins | Where-Object { $_.W -ge 800 -and $_.H -ge 500 } | Select-Object -First 1
    if (-not $big) {
        Emit "step" @{ message = "正在启动剪映：$exe" }
        Start-Process -FilePath $exe
        for ($i = 0; $i -lt 45; $i++) {
            Start-Sleep -Seconds 1
            $wins = Get-JyWindows
            $big = $wins | Where-Object { $_.W -ge 800 -and $_.H -ge 500 } | Select-Object -First 1
            if ($big) { break }
        }
        Start-Sleep -Seconds 3
        $wins = Get-JyWindows
    }
    if (-not $wins -or $wins.Count -eq 0) {
        throw "未找到剪映专业版窗口，请手动启动后重试"
    }
    [void](Dismiss-Alerts $wins)
    $wins = Get-JyWindows

    # Step 2: Match draft or ensure we are on HomePage
    $homeWin = $wins | Where-Object { $_.UiaCls -like "*HomePage*" } | Select-Object -First 1
    $editWin = $wins | Where-Object { $_.UiaCls -like "*MainWindow*" } | Select-Object -First 1

    if ($editWin -and -not $homeWin) {
        # Check if already on the requested draft
        $topItems = Capture-Ocr $editWin "edit_check" 1 $false 0 0 $editWin.W 80
        $topText = ($topItems | ForEach-Object { $_.Text }) -join ""
        $shortPrefix = $draftName.Substring(0, [Math]::Min(4, $draftName.Length))
        if ($topText -notlike "*$shortPrefix*") {
            Emit "step" @{ message = "当前编辑页非目标草稿，先返回首页" }
            [void][MochiJyWin]::ForceForeground($editWin.Hwnd)
            Start-Sleep -Milliseconds 150
            # Top-right close button or Alt+F4 returns to home in JianyingPro
            [MochiJyWin]::ClickAt(($editWin.Rect.Left + $editWin.W - 22), ($editWin.Rect.Top + 22))
            Start-Sleep -Seconds 2
            $wins = Get-JyWindows
            $homeWin = $wins | Where-Object { $_.UiaCls -like "*HomePage*" } | Select-Object -First 1
        }
    }

    if (-not $editWin -or ($homeWin -and -not $editWin)) {
        if (-not $homeWin) {
            throw "未能进入剪映首页"
        }
        $fgOK = [MochiJyWin]::ForceForeground($homeWin.Hwnd)
        Emit "step" @{ message = "已置顶剪映首页（前台锁定=$fgOK）" }
        Start-Sleep -Milliseconds 400
        [void](Dismiss-Alerts (Get-JyWindows))

        $homeItems = Capture-Ocr $homeWin "home" 1 $false
        $prefix4 = $draftName.Substring(0, [Math]::Min(4, $draftName.Length))
        $suffix4 = if ($draftName.Length -gt 4) { $draftName.Substring($draftName.Length - 4) } else { $draftName }

        # Prefer search icon when draft name is long or ambiguous (multiple cards with same prefix)
        # NOTE: Never name a variable $matches in PowerShell (-match overwrites it!).
        $draftHits = @($homeItems | Where-Object { $_.RelY -gt [int]($homeWin.H * 0.65) -and ($_.Text -like "*$prefix4*" -or $_.Text -like "*$suffix4*") })
        $clickX = 0; $clickY = 0
        if ($draftHits.Count -eq 1) {
            $hit = $draftHits[0]
            $clickX = $hit.X; $clickY = $hit.Y - 70
            Emit "step" @{ message = "首页 OCR 精确命中草稿：$($hit.Text)" }
        } else {
            # Locate "本地草稿" row and click the Q search button right of it
            $localRow = $homeItems | Where-Object { $_.Text -match "本地草稿" } | Select-Object -First 1
            if ($localRow) {
                $searchBtn = $homeItems | Where-Object { [Math]::Abs($_.RelY - $localRow.RelY) -lt 25 -and $_.RelX -gt [int]($homeWin.W * 0.72) -and $_.RelX -lt [int]($homeWin.W * 0.85) -and $_.Text -match "^[Qq]$" } | Sort-Object RelX | Select-Object -First 1
                $sx = if ($searchBtn) { $searchBtn.X } else { $homeWin.Rect.Left + [int]($homeWin.W * 0.793) }
                $sy = if ($searchBtn) { $searchBtn.Y } else { $localRow.Y }
                Emit "step" @{ message = "使用首页搜索定位草稿：$draftName ($sx,$sy)" }
                [void][MochiJyWin]::ForceForeground($homeWin.Hwnd)
                [MochiJyWin]::ClickAt($sx, $sy)
                Start-Sleep -Milliseconds 450
                [System.Windows.Forms.Clipboard]::SetText($draftName)
                [MochiJyWin]::SendCtrlKey(0x56) # Ctrl+V
                Start-Sleep -Milliseconds 500
                [MochiJyWin]::SendKey(0x0D) # Enter
                Start-Sleep -Milliseconds 1200
                $filtered = Capture-Ocr $homeWin "home_search" 1 $true
                $fhit = $filtered | Where-Object { $_.RelY -gt [int]($homeWin.H * 0.65) -and ($_.Text -like "*$prefix4*" -or $_.Text -like "*$suffix4*") } | Sort-Object RelX | Select-Object -First 1
                if ($fhit) {
                    $clickX = $fhit.X; $clickY = $fhit.Y - 70
                    Emit "step" @{ message = "搜索命中草稿卡片：$($fhit.Text) ($clickX,$clickY)" }
                }
            }
            if ($clickX -eq 0 -and $draftHits.Count -gt 0) {
                $hit = $draftHits | Sort-Object RelX | Select-Object -First 1
                $clickX = $hit.X; $clickY = $hit.Y - 70
                Emit "step" @{ message = "使用首个匹配草稿卡片：$($hit.Text) ($clickX,$clickY)" }
            }
        }
        if ($clickX -eq 0) {
            throw "在剪映首页未识别到草稿：$draftName"
        }

        [void][MochiJyWin]::ForceForeground($homeWin.Hwnd)
        Start-Sleep -Milliseconds 200
        [MochiJyWin]::ClickAt($clickX, $clickY)

        # Wait for MainWindow while dismissing LVAlertDialog popups
        $editWin = $null
        for ($i = 0; $i -lt 45; $i++) {
            Start-Sleep -Seconds 1
            $wins = Get-JyWindows
            [void](Dismiss-Alerts $wins)
            $editWin = $wins | Where-Object { $_.UiaCls -like "*MainWindow*" } | Select-Object -First 1
            if ($editWin) {
                Emit "step" @{ message = "已进入剪映编辑页（耗时 $($i+1)s）" }
                break
            }
            if ($i -eq 6) {
                $hw = $wins | Where-Object { $_.UiaCls -like "*HomePage*" } | Select-Object -First 1
                if ($hw) {
                    [void][MochiJyWin]::ForceForeground($hw.Hwnd)
                    [MochiJyWin]::ClickAt($clickX, $clickY)
                }
            }
        }
        if (-not $editWin) {
            throw "点击草稿后未能进入编辑页，请检查剪映弹窗或窗口遮挡"
        }
        Start-Sleep -Seconds 2
    }

    # Step 3: Maximize Edit page so titlebar is fully on-screen, then click top-right cyan "导出" button
    [void][MochiJyWin]::ShowWindow($editWin.Hwnd, 3) # SW_MAXIMIZE
    Start-Sleep -Milliseconds 500
    $wins = Get-JyWindows
    $editWin = $wins | Where-Object { $_.UiaCls -like "*MainWindow*" } | Select-Object -First 1
    [void][MochiJyWin]::ForceForeground($editWin.Hwnd)
    # Wait: ForceForeground uses SW_RESTORE; re-apply SW_MAXIMIZE after focus lock
    [void][MochiJyWin]::ShowWindow($editWin.Hwnd, 3)
    Start-Sleep -Milliseconds 400
    $wins = Get-JyWindows
    $editWin = $wins | Where-Object { $_.UiaCls -like "*MainWindow*" } | Select-Object -First 1

    $beforeHwnds = @($wins | ForEach-Object { $_.Hwnd.ToInt64() })
    $topCyan = Find-CyanButton $editWin "top_export" ([Math]::Max(0, $editWin.W - 600)) 0 $editWin.W 85 900 $true
    if ($topCyan) {
        Emit "step" @{ message = "命中顶部青色「导出」按钮 ($($topCyan.X),$($topCyan.Y), 面积=$($topCyan.Pixels)px)" }
        [MochiJyWin]::ClickAt($topCyan.X, $topCyan.Y)
    } else {
        $cropX = [Math]::Max(0, $editWin.W - 600)
        $topRight = Capture-Ocr $editWin "top_right" 2 $true $cropX 0 600 90
        $topExp = $topRight | Where-Object { $_.Text -match "导出" -and $_.Text -notmatch "分享" } | Select-Object -First 1
        if ($topExp) {
            Emit "step" @{ message = "OCR 命中顶部「导出」按钮 ($($topExp.X),$($topExp.Y))" }
            [MochiJyWin]::ClickAt($topExp.X, $topExp.Y)
        } else {
            Emit "step" @{ message = "未命中顶部「导出」按钮，尝试 Ctrl+E" }
            [MochiJyWin]::SendCtrlKey(0x45)
        }
    }
    Start-Sleep -Seconds 2

    # Wait for NEW modal window (not in $beforeHwnds, ignore MessageWindow & EditPanel preview overlay)
    $exportPanel = $null
    for ($i = 0; $i -lt 8; $i++) {
        $winsNow = Get-JyWindows
        $exportPanel = $winsNow | Where-Object {
            ($beforeHwnds -notcontains $_.Hwnd.ToInt64()) -and
            $_.UiaCls -notlike "*MessageWindow*" -and
            $_.UiaCls -notlike "*EditPanel*" -and
            $_.W -ge 300 -and $_.H -ge 200
        } | Sort-Object { $_.W * $_.H } -Descending | Select-Object -First 1
        if ($exportPanel) { break }
        Start-Sleep -Milliseconds 500
    }
    if (-not $exportPanel) {
        # Fallback: maybe Ctrl+E / click opened modal inside a different window or Ctrl+M is bound
        Emit "step" @{ message = "未检测到新导出弹窗，补充尝试 Ctrl+M" }
        [void][MochiJyWin]::ForceForeground($editWin.Hwnd)
        [MochiJyWin]::SendCtrlKey(0x4D)
        Start-Sleep -Seconds 2
        $winsNow = Get-JyWindows
        $exportPanel = $winsNow | Where-Object {
            ($beforeHwnds -notcontains $_.Hwnd.ToInt64()) -and
            $_.UiaCls -notlike "*MessageWindow*" -and
            $_.UiaCls -notlike "*EditPanel*" -and
            $_.W -ge 300 -and $_.H -ge 200
        } | Sort-Object { $_.W * $_.H } -Descending | Select-Object -First 1
    }

    $targetModal = if ($exportPanel) { $exportPanel } else { $editWin }
    Emit "step" @{ message = "目标导出窗口：cls=$($targetModal.UiaCls) size=$($targetModal.W)x$($targetModal.H) rect=($($targetModal.Rect.Left),$($targetModal.Rect.Top))" }
    [void][MochiJyWin]::ForceForeground($targetModal.Hwnd)
    Start-Sleep -Milliseconds 500
    # CopyFromScreen handles Qt6 D3D hardware-accelerated export dialog surfaces
    $modalItems = Capture-Ocr $targetModal "export_modal" 2 $true
    $modalSummary = (($modalItems | Select-Object -First 35 | ForEach-Object { $_.Text }) -join " | ")
    Emit "step" @{ message = "导出面板识别项：$modalSummary" }

    # Detect export directory text if visible
    $detectedDir = ""
    foreach ($it in $modalItems) {
        if ($it.Text -match "([A-Za-z]:\\[^\|:*?<>]+)") {
            $candDir = $Matches[1].Trim()
            if (Test-Path $candDir) { $detectedDir = $candDir; break }
        }
    }
    if ($detectedDir) {
        Emit "export_dir" @{ exportDir = $detectedDir }
    }

    if ($dryRun) {
        Emit "step" @{ message = "DryRun 模式：已成功打开导出面板，按 ESC 取消不实际渲染" }
        [MochiJyWin]::SendKey(0x1B)
        [MochiJyWin]::ReleaseTopmost($editWin.Hwnd)
        Emit "done" @{ outputPath = ""; exportDir = $detectedDir }
        exit 0
    }

    # Find confirm "导出" button (prefer bright cyan CTA button in bottom-right of modal, fallback OCR)
    $confirmBtn = Find-CyanButton $targetModal "modal_confirm" ([int]($targetModal.W * 0.45)) ([int]($targetModal.H * 0.72)) $targetModal.W $targetModal.H 900 $true
    if ($confirmBtn) {
        Emit "step" @{ message = "命中导出弹窗青色确认按钮 ($($confirmBtn.X),$($confirmBtn.Y), 面积=$($confirmBtn.Pixels)px)" }
    } else {
        $confirmBtns = @($modalItems | Where-Object { $_.Text -eq "导出" -or ($_.Text -match "导出" -and $_.Text -notmatch "至|封面|音频|字幕|设置|预设|记录|完成|中") })
        $confirmBtn = $confirmBtns | Sort-Object RelY -Descending | Select-Object -First 1
    }
    if (-not $confirmBtn) {
        throw "在导出面板中未找到「导出」确认按钮"
    }

    # Snapshot candidate export dirs right before clicking Export
    $watchDirs = @()
    if ($detectedDir) { $watchDirs += $detectedDir }
    if ($outputDir)   { $watchDirs += $outputDir }
    $userHome = $env:USERPROFILE
    $watchDirs += @(
        (Join-Path $userHome "Videos"),
        (Join-Path $userHome "Desktop"),
        (Join-Path $userHome "Downloads"),
        "D:\Videos",
        "E:\Videos"
    )
    $watchDirs = $watchDirs | Where-Object { $_ -and (Test-Path $_) } | Select-Object -Unique

    $exportStart = Get-Date
    Emit "step" @{ message = "点击导出确认按钮 ($($confirmBtn.X),$($confirmBtn.Y))" }
    [void][MochiJyWin]::ForceForeground($targetModal.Hwnd)
    [MochiJyWin]::ClickAt($confirmBtn.X, $confirmBtn.Y)

    # Step 4: Poll for finished MP4 stabilization + completion dialog
    $foundFile = ""
    $prevSize = -1
    $stableHits = 0
    $deadline = (Get-Date).AddSeconds($timeoutSec)
    while ((Get-Date) -lt $deadline) {
        Start-Sleep -Milliseconds 1500
        # Check for new/updated MP4 or MOV
        $cand = $null
        $bestTime = $exportStart.AddSeconds(-3)
        foreach ($d in $watchDirs) {
            try {
                $files = Get-ChildItem -Path $d -File -ErrorAction SilentlyContinue | Where-Object {
                    $_.Extension -match "\.(mp4|mov)$" -and $_.LastWriteTime -ge $exportStart.AddSeconds(-2) -and $_.Length -gt 65536
                }
                foreach ($f in $files) {
                    if ($f.LastWriteTime -gt $bestTime) {
                        $bestTime = $f.LastWriteTime
                        $cand = $f
                    }
                }
            } catch {}
        }
        if ($cand) {
            if ($cand.FullName -eq $foundFile -and $cand.Length -eq $prevSize) {
                $stableHits++
                if ($stableHits -ge 2) {
                    Emit "step" @{ message = "检测到成片写入完成：$($cand.FullName) ($([Math]::Round($cand.Length/1MB,2)) MB)" }
                    break
                }
            } else {
                $foundFile = $cand.FullName
                $prevSize = $cand.Length
                $stableHits = 0
            }
        }
        # Dismiss "导出成功" / check completion dialog
        $curWins = Get-JyWindows
        $ep = $curWins | Where-Object { $_.UiaCls -like "*EditPanel*" } | Select-Object -First 1
        if ($ep) {
            $pItems = Capture-Ocr $ep "progress" 1 $true
            $doneHit = $pItems | Where-Object { $_.Text -match "关闭|完成" } | Select-Object -First 1
            $succHit = $pItems | Where-Object { $_.Text -match "已导出|导出成功|视频已保存" } | Select-Object -First 1
            if ($succHit -and $doneHit) {
                Emit "step" @{ message = "导出完成弹窗出现，点击：$($doneHit.Text)" }
                [MochiJyWin]::ClickAt($doneHit.X, $doneHit.Y)
                Start-Sleep -Seconds 1
                if ($foundFile -and (Test-Path $foundFile)) { break }
            }
        }
    }

    if (-not $foundFile -or -not (Test-Path $foundFile)) {
        throw "等待导出完成超时（${timeoutSec}s），未检测到新生成的 MP4 文件"
    }

    # Close any lingering export modal and release topmost
    [MochiJyWin]::SendKey(0x1B)
    Start-Sleep -Milliseconds 400
    [MochiJyWin]::ReleaseTopmost($editWin.Hwnd)

    if ($returnHome) {
        $winsAfter = Get-JyWindows
        $ew = $winsAfter | Where-Object { $_.UiaCls -like "*MainWindow*" } | Select-Object -First 1
        if ($ew) {
            [void][MochiJyWin]::ForceForeground($ew.Hwnd)
            [MochiJyWin]::ClickAt(($ew.Rect.Left + $ew.W - 22), ($ew.Rect.Top + 22))
        }
    }

    $fi = Get-Item $foundFile
    Emit "done" @{
        outputPath = $fi.FullName
        exportDir  = $fi.DirectoryName
        fileSize   = [int64]$fi.Length
    }
} catch {
    Emit "error" @{ message = ($_.Exception.Message + " | " + $_.InvocationInfo.PositionMessage) }
    exit 1
} finally {
    try { [MochiJyWin]::ReleaseAllTopmost() } catch {}
    if ($workTmp -and (Test-Path $workTmp)) {
        Remove-Item -Path $workTmp -Recurse -Force -ErrorAction SilentlyContinue
    }
}
`
