package publisher

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// publishDouyin replicates the Douyin Creator Center upload flow natively in go-rod.
func publishDouyin(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	targetURL := "https://creator.douyin.com/creator-micro/content/upload"
	files := []string{req.VideoPath}
	if req.Mode == "images" {
		targetURL = "https://creator.douyin.com/creator-micro/content/post/image"
		files = req.ImagePaths
	}
	if len(files) == 0 || strings.TrimSpace(files[0]) == "" {
		return errors.New("缺少待上传的视频或图片文件")
	}

	logf("正在打开抖音创作者上传页…")
	if err := page.Navigate(targetURL); err != nil {
		return fmt.Errorf("打开抖音上传页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(1800, 2600)

	if info, err := page.Info(); err == nil && (strings.Contains(info.URL, "/login") || strings.Contains(info.URL, "sso.douyin.com")) {
		return errors.New("抖音登录态已失效，请点击账号卡片上的「重新扫码」")
	}

	logf("正在注入媒体文件…")
	fileInput, err := page.Timeout(30 * time.Second).Element(`input[type="file"]`)
	if err != nil {
		return errors.New("未找到抖音文件上传控件，可能页面未完全加载或登录已失效")
	}
	if err := fileInput.SetFiles(files); err != nil {
		return fmt.Errorf("注入文件失败: %w", err)
	}

	logf("等待视频上传解析及编辑表单加载…")
	// Wait for title input to appear (indicates upload page transitioned to editor).
	titleSelectors := []string{
		`input[placeholder*="填写作品标题"]`,
		`input[placeholder*="标题"]`,
		`.semi-input`,
	}
	var titleEl *rod.Element
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		for _, sel := range titleSelectors {
			if el, e := page.Timeout(1500 * time.Millisecond).Element(sel); e == nil && el != nil {
				titleEl = el
				break
			}
		}
		if titleEl != nil {
			break
		}
		humanSleep(1000, 1400)
	}
	if titleEl == nil {
		return errors.New("等待抖音编辑表单超时（可能仍在上传或页面结构更新）")
	}

	// Fill title (max 30 chars on Douyin)
	if t := truncateRunes(req.Title, 30); t != "" {
		logf("正在填写标题：" + t)
		_ = titleEl.Click("left", 1)
		humanSleep(200, 400)
		_ = titleEl.SelectAllText()
		_ = titleEl.Input(t)
		humanSleep(300, 600)
	}

	// Fill description + #tags
	if editorEl, e := page.Timeout(8 * time.Second).Element(`.zone-container, [contenteditable="true"]`); e == nil && editorEl != nil {
		_ = editorEl.Click("left", 1)
		humanSleep(250, 450)
		if body := strings.TrimSpace(req.Body); body != "" {
			_ = page.InsertText(body + " ")
			humanSleep(300, 500)
		}
		for _, rawTag := range req.Tags {
			tag := strings.TrimPrefix(strings.TrimSpace(rawTag), "#")
			if tag == "" {
				continue
			}
			_ = page.InsertText("#" + tag)
			humanSleep(450, 750)
			pressEnter(page)
			humanSleep(250, 450)
		}
	}

	if !req.AutoClickPublish {
		logf("已自动填充完毕！当前已关闭「自动点击发布」，请在弹出的浏览器中人工确认并点击发布")
		humanSleep(1500, 2000)
		return nil
	}

	// Wait until video finishes uploading ("重新上传" visible or publish button enabled).
	logf("等待视频上传完成并准备点击发布…")
	pubDeadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(pubDeadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		btn, bErr := page.Timeout(2*time.Second).ElementR("button", "^发布$")
		if bErr == nil && btn != nil {
			if disabled, _ := btn.Attribute("disabled"); disabled == nil {
				humanSleep(800, 1400)
				if cErr := btn.Click("left", 1); cErr != nil {
					return fmt.Errorf("点击发布按钮失败: %w", cErr)
				}
				logf("已点击「发布」按钮，等待结果确认…")
				humanSleep(3500, 5000)
				return nil
			}
		}
		humanSleep(1500, 2200)
	}
	return errors.New("等待抖音「发布」按钮可用超时，已保留失败截图")
}
