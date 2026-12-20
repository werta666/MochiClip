package publisher

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

func publishZhihu(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("zhihu")
	files := firstMediaFiles(req)
	if req.Mode == "images" {
		logf("正在打开知乎专栏编辑页…")
		if err := page.Navigate(spec.ImageUploadURL); err != nil {
			return err
		}
		_ = page.WaitLoad()
		humanSleep(2000, 3000)
		if err := checkLoginRedirect(page, spec); err != nil {
			return err
		}
		if titleEl, err := waitAnyElement(ctx, page, []string{`textarea[placeholder*="请输入标题"]`}, 30*time.Second); err == nil {
			_ = fillTextField(titleEl, truncateRunes(req.Title, 100))
		}
		if bodyEl, err := waitAnyElement(ctx, page, []string{`div[contenteditable="true"][role="textbox"]`}, 15*time.Second); err == nil {
			fillContentEditable(page, bodyEl, req.Body, req.Tags, false)
		}
		if len(files) > 0 {
			_ = setFileInput(ctx, page, []string{`input[type="file"][accept^="image/webp"][multiple]`, `input[type="file"][accept*="image"]`}, files, 15*time.Second)
		}
		if !req.AutoClickPublish {
			logf("知乎图文表单已填充完毕，请人工确认后点击「发布」")
			return nil
		}
		return waitAndClickPublish(ctx, page, []string{"发布"}, 60*time.Second, logf)
	}

	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开知乎视频上传页…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return err
	}
	_ = page.WaitLoad()
	humanSleep(2000, 3000)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}
	if err := setFileInput(ctx, page, []string{`input[type="file"]`}, files, 35*time.Second); err != nil {
		return errors.New("未找到知乎视频上传控件，可能登录态已失效")
	}
	if titleEl, err := waitAnyElement(ctx, page, []string{`.VideoUploadForm-item textarea`, `textarea`}, 90*time.Second); err == nil {
		_ = fillTextField(titleEl, truncateRunes(req.Title, 80))
	}
	if descEl, err := page.Timeout(8 * time.Second).Element(`.VideoUploadForm-item [contenteditable="true"][role="textbox"], [contenteditable="true"]`); err == nil && descEl != nil {
		fillContentEditable(page, descEl, req.Body, req.Tags, false)
	}
	if !req.AutoClickPublish {
		logf("知乎视频表单已填充完毕，请人工选择领域后点击「发布」")
		return nil
	}
	return waitAndClickPublish(ctx, page, []string{"发布"}, 3*time.Minute, logf)
}

func publishWeibo(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("weibo")
	files := firstMediaFiles(req)
	target := spec.UploadURL
	if req.Mode == "images" {
		target = spec.ImageUploadURL
	}
	logf("正在打开微博发布页…")
	if err := page.Navigate(target); err != nil {
		return err
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}
	if len(files) > 0 {
		_ = setFileInput(ctx, page, []string{`input[type="file"]`}, files, 35*time.Second)
	}
	if titleEl, err := waitAnyElement(ctx, page, []string{`input[placeholder*="填写标题"]`}, 20*time.Second); err == nil {
		_ = fillTextField(titleEl, truncateRunes(req.Title, 30))
	}
	if descEl, err := waitAnyElement(ctx, page, []string{`textarea[placeholder*="有什么新鲜事"]`, `textarea`}, 20*time.Second); err == nil {
		body := strings.TrimSpace(req.Body)
		if body == "" {
			body = req.Title
		}
		fillContentEditable(page, descEl, body, req.Tags, true)
	}
	if !req.AutoClickPublish {
		logf("微博表单已填充完毕，请人工确认后点击「发布」")
		return nil
	}
	return waitAndClickPublish(ctx, page, []string{"发布", "发送"}, 3*time.Minute, logf)
}

func publishDayu(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("dayu")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开大鱼号视频发布页…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return err
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}
	if err := setFileInput(ctx, page, []string{`input[type="file"][name="file"]`, `input[type="file"]`}, files, 35*time.Second); err != nil {
		return errors.New("未找到大鱼号视频上传控件")
	}
	if titleEl, err := waitAnyElement(ctx, page, []string{`[contenteditable="true"][placeholder*="视频标题"]`, `[contenteditable="true"]`}, 90*time.Second); err == nil {
		_ = fillTextField(titleEl, truncateRunes(req.Title, 30))
	}
	if descEl, err := page.Timeout(8 * time.Second).Element(`.w-form-field textarea, textarea`); err == nil && descEl != nil {
		_ = fillTextField(descEl, req.Body)
	}
	if strings.TrimSpace(req.CoverPath) != "" {
		_ = setFileInput(ctx, page, []string{`#coverImg input[type="file"]`}, []string{req.CoverPath}, 6*time.Second)
	}
	if !req.AutoClickPublish {
		logf("大鱼号表单已填充完毕，请人工选择分类后点击「发表」")
		return nil
	}
	if err := waitAndClickPublish(ctx, page, []string{"发表"}, 3*time.Minute, logf); err != nil {
		return err
	}
	humanSleep(1200, 1800)
	_ = clickVisibleButtonByText(page, []string{"确认发表"})
	return nil
}

func publishAlipay(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("alipay")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开支付宝生活号创作平台…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return err
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}
	_ = clickVisibleButtonByText(page, []string{"发布视频"})
	humanSleep(1500, 2200)
	if err := setFileInput(ctx, page, []string{`input[type="file"]`}, files, 35*time.Second); err != nil {
		return errors.New("未找到支付宝生活号视频上传控件")
	}
	if titleEl, err := waitAnyElement(ctx, page, []string{`input[placeholder*="一个好的标题"]`, `input[placeholder*="标题"]`}, 90*time.Second); err == nil {
		_ = fillTextField(titleEl, truncateRunes(req.Title, 30))
	}
	if descEl, err := page.Timeout(8 * time.Second).Element(`textarea[placeholder*="填写作品描述"], textarea`); err == nil && descEl != nil {
		_ = fillTextField(descEl, req.Body)
	}
	if !req.AutoClickPublish {
		logf("支付宝生活号表单已填充完毕，请人工确认后点击「确认发布」")
		return nil
	}
	if err := waitAndClickPublish(ctx, page, []string{"确认发布"}, 3*time.Minute, logf); err != nil {
		return err
	}
	humanSleep(1500, 2200)
	_ = clickVisibleButtonByText(page, []string{"继续发布"})
	return nil
}

func publishHupu(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("hupu")
	files := firstMediaFiles(req)
	if len(files) == 0 {
		return errors.New("缺少待上传的视频文件")
	}
	logf("正在打开虎扑视频发布页…")
	if err := page.Navigate(spec.UploadURL); err != nil {
		return err
	}
	_ = page.WaitLoad()
	humanSleep(2000, 3000)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}
	if err := setFileInput(ctx, page, []string{`input[type="file"]`}, files, 35*time.Second); err != nil {
		return errors.New("未找到虎扑视频上传控件")
	}
	if titleEl, err := waitAnyElement(ctx, page, []string{`input[placeholder*="请输入标题"]`, `input[placeholder*="标题"]`}, 90*time.Second); err == nil {
		t := strings.TrimSpace(req.Title)
		if len([]rune(t)) < 4 {
			t += " 视频分享"
		}
		_ = fillTextField(titleEl, truncateRunes(t, 40))
	}
	if descEl, err := page.Timeout(8 * time.Second).Element(`textarea[placeholder*="请输入简介"], textarea`); err == nil && descEl != nil {
		fillContentEditable(page, descEl, req.Body, req.Tags, true)
	}
	if !req.AutoClickPublish {
		logf("虎扑表单已填充完毕，请人工确认后点击「确定发布」")
		return nil
	}
	return waitAndClickPublish(ctx, page, []string{"确定发布", "发布"}, 3*time.Minute, logf)
}

func publishWechatMP(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("wechat")
	logf("正在打开微信公众号后台…")
	if err := page.Navigate(spec.CheckURL); err != nil {
		return err
	}
	_ = page.WaitLoad()
	humanSleep(2000, 3000)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}
	info, err := page.Info()
	if err != nil {
		return err
	}
	parsed, _ := url.Parse(info.URL)
	token := parsed.Query().Get("token")
	if token == "" {
		return errors.New("微信公众号登录态无效（URL 缺少 token），请重新扫码登录")
	}
	editorURL := fmt.Sprintf("https://mp.weixin.qq.com/cgi-bin/appmsg?t=media/appmsg_edit_v2&action=edit&isNew=1&type=77&createType=0&token=%s&lang=zh_CN", url.QueryEscape(token))
	if err := page.Navigate(editorURL); err != nil {
		return err
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)

	if titleEl, err := waitAnyElement(ctx, page, []string{`#title`, `input[name="title"]`}, 30*time.Second); err == nil {
		_ = fillTextField(titleEl, truncateRunes(req.Title, 64))
	}
	if bodyEl, err := waitAnyElement(ctx, page, []string{`#ueditor_0 .ProseMirror`, `.ProseMirror[contenteditable="true"]`}, 15*time.Second); err == nil {
		fillContentEditable(page, bodyEl, req.Body, req.Tags, false)
	}
	if len(req.ImagePaths) > 0 {
		_ = setFileInput(ctx, page, []string{`input[type="file"][accept*="image"]`}, req.ImagePaths, 15*time.Second)
	}
	if !req.AutoClickPublish {
		logf("微信公众号草稿已自动填充完毕，请在浏览器中确认封面与群发设置后点击「发表」")
		return nil
	}
	return waitAndClickPublish(ctx, page, []string{"发表"}, 60*time.Second, logf)
}

func publishXueqiu(ctx context.Context, page *rod.Page, req PublishRequest, logf func(string)) error {
	spec, _ := GetPlatform("xueqiu")
	logf("正在打开雪球长文编辑页…")
	if err := page.Navigate(spec.ImageUploadURL); err != nil {
		return err
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return err
	}
	if titleEl, err := waitAnyElement(ctx, page, []string{`input[placeholder="请输入标题"]`, `input[placeholder*="标题"]`}, 30*time.Second); err == nil {
		_ = fillTextField(titleEl, truncateRunes(req.Title, 60))
	}
	if bodyEl, err := waitAnyElement(ctx, page, []string{`#editor > [contenteditable="true"]`, `[contenteditable="true"]`}, 15*time.Second); err == nil {
		fillContentEditable(page, bodyEl, req.Body, req.Tags, false)
	}
	if !req.AutoClickPublish {
		logf("雪球图文已填充完毕，请人工预览确认后点击「发布」")
		return nil
	}
	return waitAndClickPublish(ctx, page, []string{"发布"}, 60*time.Second, logf)
}
