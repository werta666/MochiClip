package editor

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const windowsFFmpegZipURL = "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip"

// InstallPortableFFmpeg downloads and extracts ffmpeg.exe + ffprobe.exe into targetBinDir.
func InstallPortableFFmpeg(ctx context.Context, targetBinDir string, onProgress func(pct float64, msg string)) (string, string, error) {
	if runtime.GOOS != "windows" {
		return "", "", errors.New("自动下载便携 FFmpeg 目前仅支持 Windows，macOS 请使用 brew install ffmpeg")
	}
	if err := os.MkdirAll(targetBinDir, 0o755); err != nil {
		return "", "", err
	}

	if onProgress != nil {
		onProgress(2, "正在连接 FFmpeg 官方镜像…")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, windowsFFmpegZipURL, nil)
	if err != nil {
		return "", "", err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("下载 FFmpeg 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("下载 FFmpeg HTTP %d", resp.StatusCode)
	}

	tmpZip := filepath.Join(targetBinDir, "ffmpeg-download.zip.part")
	defer os.Remove(tmpZip)

	outFile, err := os.Create(tmpZip)
	if err != nil {
		return "", "", err
	}

	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 64*1024)
	lastReport := time.Now()
	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := outFile.Write(buf[:n]); wErr != nil {
				outFile.Close()
				return "", "", wErr
			}
			downloaded += int64(n)
			if onProgress != nil && time.Since(lastReport) > 250*time.Millisecond {
				lastReport = time.Now()
				if total > 0 {
					pct := 5 + (float64(downloaded)/float64(total))*80
					onProgress(pct, fmt.Sprintf("正在下载 FFmpeg (%.1f / %.1f MB)…", float64(downloaded)/(1<<20), float64(total)/(1<<20)))
				} else {
					onProgress(40, fmt.Sprintf("正在下载 FFmpeg (%.1f MB)…", float64(downloaded)/(1<<20)))
				}
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			outFile.Close()
			return "", "", rErr
		}
	}
	if err := outFile.Close(); err != nil {
		return "", "", err
	}

	if onProgress != nil {
		onProgress(88, "正在解压 ffmpeg.exe 与 ffprobe.exe…")
	}

	zr, err := zip.OpenReader(tmpZip)
	if err != nil {
		return "", "", fmt.Errorf("解压 FFmpeg 失败: %w", err)
	}
	defer zr.Close()

	var ffPath, fpPath string
	for _, f := range zr.File {
		base := strings.ToLower(filepath.Base(f.Name))
		if base != "ffmpeg.exe" && base != "ffprobe.exe" {
			continue
		}
		dst := filepath.Join(targetBinDir, base)
		if err := extractZipFile(f, dst); err != nil {
			return "", "", err
		}
		if base == "ffmpeg.exe" {
			ffPath = dst
		} else {
			fpPath = dst
		}
	}
	if ffPath == "" {
		return "", "", errors.New("压缩包中未找到 ffmpeg.exe")
	}
	if onProgress != nil {
		onProgress(100, "FFmpeg 安装完成")
	}
	return ffPath, fpPath, nil
}

func extractZipFile(f *zip.File, dst string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, rc)
	return err
}
