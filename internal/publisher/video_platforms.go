package publisher

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

func publishTencent(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("tencent")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开微信视频号助手…")
	if err := page.Navigate(spec.CheckURL); err != nil {
		return fmt.Errorf("打开视频号助手失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}

	// Prefer clicking the visible「发表视频」entry from homepage so Vue mounts properly.
	if !clickVisibleButtonByText(page, []string{"发表视频"}) {
		_ = page.Navigate(spec.UploadURL)
		_ = page.WaitLoad()
	}
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}

	logf("正在注入视频文件…")
	if err := setFileInput(ctx, page, []string{`input[type="file"]`}, files, 35*time.Second); err != nil {
		return errors.New("未找到视频号文件上传框，可能登录态已失效或页面未加载完毕")
	}
	humanSleep(1500, 2200)
	// Dismiss optional「切换视频号」dialog if displayed.
	if hasVisibleSelector(page, ".changeAccount-dialog") {
		_ = clickVisibleButtonByText(page, []string{"取消"})
	}

	logf("等待视频号编辑表单加载…")
	shortEl, _ := waitAnyElement(ctx, page, []string{
		`input[placeholder*="填写短标题"]`,
		`input[placeholder*="短标题"]`,
	}, 60*time.Second)
	if shortEl != nil {
		_ = fillTextField(shortEl, truncateRunes(req.Title, 15))
	}
	if descEl, err := page.Timeout(8 * time.Second).Element(`div.input-editor[contenteditable="true"], [contenteditable="true"]`); err == nil && descEl != nil {
		body := strings.TrimSpace(req.Body)
		if body == "" {
			body = req.Title
		}
		fillContentEditable(page, descEl, body, req.Tags, false)
	}

	if !req.AutoClickPublish {
		logf("视频号表单已自动填充完毕，请在浏览器中确认并点击「发表」")
		humanSleep(1500, 2000)
		return nil
	}
	logf("等待视频上传完成并点击「发表」…")
	return waitAndClickPublish(ctx, page, []string{"发表"}, 3*time.Minute, logf)
}

func publishKuaishou(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("kuaishou")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频或图片文件")
	}
	logf("正在打开快手创作者服务平台…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return fmt.Errorf("打开快手上传页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}
	dismissCommonPopups(page)

	if req.Mode == "images" {
		_ = clickVisibleButtonByText(page, []string{"图文", "上传图片"})
		humanSleep(800, 1400)
	}

	logf("正在注入媒体文件…")
	if err := setFileInput(ctx, page, []string{
		`div.progress-div [class^="upload-btn-input"]`,
		`input[type="file"]`,
	}, files, 35*time.Second); err != nil {
		return errors.New("未找到快手文件上传控件，可能登录态已失效")
	}
	humanSleep(2000, 3000)
	dismissCommonPopups(page)

	logf("等待快手编辑表单加载…")
	editorEl, err := waitAnyElement(ctx, page, []string{
		`div[contenteditable="true"]`,
		`textarea`,
	}, 90*time.Second)
	if err != nil {
		return errors.New("等待快手作品描述输入框超时")
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		body = req.Title
	}
	maxTags := req.Tags
	if len(maxTags) > 3 {
		maxTags = maxTags[:3]
	}
	fillContentEditable(page, editorEl, body, maxTags, false)

	if !req.AutoClickPublish {
		logf("快手表单已自动填充完毕，请在浏览器中确认并点击「发布」")
		humanSleep(1500, 2000)
		return nil
	}
	if err := waitAndClickPublish(ctx, page, []string{"发布"}, 3*time.Minute, logf); err != nil {
		return err
	}
	humanSleep(1200, 1800)
	_ = clickVisibleButtonByText(page, []string{"确认发布"})
	return nil
}

func publishBilibili(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("bilibili")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开 B站创作中心投稿页…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return fmt.Errorf("打开 B站投稿页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2500, 3500)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}

	logf("正在注入视频文件…")
	if err := setFileInput(ctx, page, []string{
		`input[type="file"][accept*="video"]`,
		`input[type="file"]`,
	}, files, 35*time.Second); err != nil {
		return errors.New("未找到 B站视频上传控件，可能登录态已失效")
	}

	logf("等待 B站投稿表单加载…")
	titleEl, err := waitAnyElement(ctx, page, []string{
		`input[placeholder*="请输入稿件标题"]`,
		`input[placeholder*="标题"]`,
	}, 90*time.Second)
	if err != nil {
		return errors.New("等待 B站标题输入框超时")
	}
	_ = fillTextField(titleEl, truncateRunes(req.Title, 80))

	if tagEl, tErr := page.Timeout(6 * time.Second).Element(`input[placeholder*="按回车键Enter创建标签"], input[placeholder*="标签"]`); tErr == nil && tagEl != nil {
		_ = tagEl.Click("left", 1)
		for i, rawTag := range req.Tags {
			if i >= 10 {
				break
			}
			tag := strings.Trim(strings.TrimSpace(rawTag), "#")
			if tag == "" {
				continue
			}
			_ = page.InsertText(tag)
			humanSleep(250, 400)
			pressEnter(page)
			humanSleep(250, 400)
		}
	}
	if descEl, dErr := page.Timeout(6 * time.Second).Element(`.ql-editor, [contenteditable="true"], textarea`); dErr == nil && descEl != nil {
		body := strings.TrimSpace(req.Body)
		if body == "" {
			body = req.Title
		}
		fillContentEditable(page, descEl, body, nil, false)
	}

	if !req.AutoClickPublish {
		logf("B站投稿表单已自动填充完毕，请在浏览器中确认分区并点击「立即投稿」")
		humanSleep(1500, 2000)
		return nil
	}
	return waitAndClickPublish(ctx, page, []string{"立即投稿", "投稿"}, 3*time.Minute, logf)
}

func publishBaijiahao(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("baijiahao")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开百家号视频发布页…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return fmt.Errorf("打开百家号发布页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}

	logf("正在注入视频文件…")
	if err := setFileInput(ctx, page, []string{
		`input[type="file"][accept*="video"]`,
		`input[type="file"][accept*="mp4"]`,
		`div[class^='video-main-container'] input[type='file']`,
		`input[type="file"]`,
	}, files, 35*time.Second); err != nil {
		return errors.New("未找到百家号视频上传控件，可能登录态已失效")
	}

	logf("等待百家号标题编辑器加载…")
	titleEl, err := waitAnyElement(ctx, page, []string{`div[class*="contentEditable"]`, `[contenteditable="true"]`}, 90*time.Second)
	if err != nil {
		return errors.New("等待百家号标题编辑器超时")
	}
	title := strings.TrimSpace(req.Title)
	if len([]rune(title)) <= 8 {
		title += " 完整解析"
	}
	_ = fillTextField(titleEl, truncateRunes(title, 30))

	if !req.AutoClickPublish {
		logf("百家号表单已自动填充完毕，请在浏览器中确认封面与声明后点击「发布」")
		humanSleep(1500, 2000)
		return nil
	}
	return waitAndClickPublish(ctx, page, []string{"发布"}, 3*time.Minute, logf)
}

func publishTikTok(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("tiktok")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开 TikTok Studio 上传页…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return fmt.Errorf("打开 TikTok 上传页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2500, 3500)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}

	logf("正在注入视频文件…")
	if err := setFileInput(ctx, page, []string{`input[type="file"]`}, files, 40*time.Second); err != nil {
		return errors.New("未找到 TikTok 文件上传控件，可能登录态已失效")
	}

	logf("等待 TikTok 编辑区加载…")
	editorEl, err := waitAnyElement(ctx, page, []string{
		`div.public-DraftEditor-content`,
		`[contenteditable="true"]`,
	}, 90*time.Second)
	if err == nil && editorEl != nil {
		body := strings.TrimSpace(req.Body)
		if body == "" {
			body = req.Title
		}
		fillContentEditable(page, editorEl, body, req.Tags, false)
	}

	if !req.AutoClickPublish {
		logf("TikTok 表单已自动填充完毕，请在浏览器中确认并点击「Post」")
		humanSleep(1500, 2000)
		return nil
	}
	return waitAndClickPublish(ctx, page, []string{"Post", "发布"}, 3*time.Minute, logf)
}

func publishYouTube(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("youtube")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开 YouTube Studio 上传页…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return fmt.Errorf("打开 YouTube 上传页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2800, 4000)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}

	logf("正在注入视频文件…")
	if err := setFileInput(ctx, page, []string{`input[type="file"]`}, files, 45*time.Second); err != nil {
		return errors.New("未找到 YouTube 文件上传控件，可能登录态已失效")
	}

	logf("等待 YouTube 标题编辑器加载…")
	titleEl, err := waitAnyElement(ctx, page, []string{`#title-textarea #textbox`, `#title-textarea [contenteditable="true"]`}, 90*time.Second)
	if err != nil {
		return errors.New("等待 YouTube 标题输入框超时")
	}
	_ = fillTextField(titleEl, truncateRunes(req.Title, 100))

	if descEl, dErr := page.Timeout(8 * time.Second).Element(`#description-textarea #textbox, #description-textarea [contenteditable="true"]`); dErr == nil && descEl != nil {
		fillContentEditable(page, descEl, req.Body, req.Tags, false)
	}
	if strings.TrimSpace(req.CoverPath) != "" {
		_ = setFileInput(ctx, page, []string{`#file-loader input[type="file"]`, `ytcp-thumbnail-uploader input[type="file"]`}, []string{req.CoverPath}, 6*time.Second)
	}
	if notKids, e := page.Timeout(5 * time.Second).Element(`tp-yt-paper-radio-button[name="VIDEO_MADE_FOR_KIDS_NOT_MFK"]`); e == nil && notKids != nil {
		_ = notKids.Click("left", 1)
	}

	if !req.AutoClickPublish {
		logf("YouTube 表单已自动填充完毕，请在浏览器中完成向导并点击「Publish」")
		humanSleep(1500, 2000)
		return nil
	}

	for i := 0; i < 3; i++ {
		if nextBtn, e := page.Timeout(6 * time.Second).Element(`#next-button`); e == nil && nextBtn != nil {
			_ = nextBtn.Click("left", 1)
			humanSleep(1000, 1600)
		}
	}
	if pubRadio, e := page.Timeout(8 * time.Second).Element(`tp-yt-paper-radio-button[name="PUBLIC"]`); e == nil && pubRadio != nil {
		_ = pubRadio.Click("left", 1)
		humanSleep(600, 1000)
	}
	if doneBtn, e := page.Timeout(10 * time.Second).Element(`#done-button`); e == nil && doneBtn != nil {
		if err := doneBtn.Click("left", 1); err != nil {
			return fmt.Errorf("点击 YouTube 发布按钮失败: %w", err)
		}
		logf("已点击 YouTube「Publish」按钮，等待确认…")
		humanSleep(3500, 5000)
		return nil
	}
	return errors.New("未找到 YouTube「Publish」按钮")
}
