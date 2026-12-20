package publisher

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

func waitAnyElement(ctx context.Context, page *rod.Page, selectors []string, timeout time.Duration) (*rod.Element, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		for _, sel := range selectors {
			if el, err := page.Timeout(1200 * time.Millisecond).Element(sel); err == nil && el != nil {
				return el, nil
			}
		}
		humanSleep(800, 1200)
	}
	return nil, fmt.Errorf("等待页面元素超时: %s", strings.Join(selectors, ", "))
}

// setFileInput finds a matching file input on the main page or inside child iframes and injects files.
func setFileInput(ctx context.Context, page *rod.Page, selectors []string, files []string, timeout time.Duration) error {
	if len(files) == 0 || strings.TrimSpace(files[0]) == "" {
		return errors.New("缺少待上传的媒体文件")
	}
	if len(selectors) == 0 {
		selectors = []string{`input[type="file"]`}
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		for _, sel := range selectors {
			if el, err := page.Timeout(1200 * time.Millisecond).Element(sel); err == nil && el != nil {
				if sErr := el.SetFiles(files); sErr == nil {
					return nil
				}
			}
		}
		// Fallback: inspect iframes (used by Tencent Channels, TikTok, Bilibili, etc.).
		if frames, err := page.Elements("iframe"); err == nil {
			for _, f := range frames {
				fp, fErr := f.Frame()
				if fErr != nil || fp == nil {
					continue
				}
				for _, sel := range selectors {
					if el, e := fp.Timeout(800 * time.Millisecond).Element(sel); e == nil && el != nil {
						if sErr := el.SetFiles(files); sErr == nil {
							return nil
						}
					}
				}
			}
		}
		humanSleep(900, 1400)
	}
	return fmt.Errorf("未找到文件上传控件 (%s)", strings.Join(selectors, ", "))
}

func fillTextField(el *rod.Element, text string) error {
	if el == nil || strings.TrimSpace(text) == "" {
		return nil
	}
	_ = el.Click("left", 1)
	humanSleep(200, 350)
	_ = el.SelectAllText()
	return el.Input(text)
}

func fillContentEditable(page *rod.Page, el *rod.Element, body string, tags []string, hashWrapped bool) {
	if el == nil {
		return
	}
	_ = el.Click("left", 1)
	humanSleep(250, 450)
	if b := strings.TrimSpace(body); b != "" {
		_ = page.InsertText(b + " ")
		humanSleep(250, 450)
	}
	for _, rawTag := range tags {
		tag := strings.Trim(strings.TrimSpace(rawTag), "#")
		if tag == "" {
			continue
		}
		if hashWrapped {
			_ = page.InsertText("#" + tag + "# ")
			humanSleep(300, 500)
		} else {
			_ = page.InsertText("#" + tag)
			humanSleep(450, 750)
			pressEnter(page)
			humanSleep(250, 450)
		}
	}
}

// clickVisibleButtonByText clicks the first visible, enabled button whose text matches any candidate.
// Falls back to JS click when an invisible overlay intercepts pointer events (e.g. Weibo).
func clickVisibleButtonByText(page *rod.Page, texts []string) bool {
	res, err := page.Eval(`(candidates) => {
		const els = Array.from(document.querySelectorAll('button, [role="button"], a.weui-desktop-btn'));
		for (const want of candidates) {
			const exact = els.find(el => {
				const t = (el.innerText || '').replace(/\s+/g, '').trim();
				const r = el.getBoundingClientRect();
				const disabled = el.disabled || el.getAttribute('aria-disabled') === 'true' || (el.className && String(el.className).includes('disabled'));
				return r.width > 0 && r.height > 0 && !disabled && t === want.replace(/\s+/g, '');
			});
			if (exact) {
				exact.scrollIntoView({block: 'center'});
				exact.click();
				return true;
			}
		}
		for (const want of candidates) {
			const partial = els.find(el => {
				const t = (el.innerText || '').replace(/\s+/g, '').trim();
				const r = el.getBoundingClientRect();
				const disabled = el.disabled || el.getAttribute('aria-disabled') === 'true' || (el.className && String(el.className).includes('disabled'));
				return r.width > 0 && r.height > 0 && !disabled && t.includes(want.replace(/\s+/g, ''));
			});
			if (partial) {
				partial.scrollIntoView({block: 'center'});
				partial.click();
				return true;
			}
		}
		return false;
	}`, texts)
	if err != nil {
		return false
	}
	return res.Value.Bool()
}

func waitAndClickPublish(ctx context.Context, page *rod.Page, texts []string, timeout time.Duration, logf func(string)) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if clickVisibleButtonByText(page, texts) {
			logf("已点击「" + texts[0] + "」按钮，等待结果确认…")
			humanSleep(3500, 5000)
			return nil
		}
		humanSleep(1500, 2200)
	}
	return fmt.Errorf("等待「%s」按钮可用超时，已保留失败截图", strings.Join(texts, "/"))
}

func hasVisibleSelector(page *rod.Page, selector string) bool {
	res, err := page.Eval(`(sel) => {
		const el = document.querySelector(sel);
		if (!el) return false;
		const r = el.getBoundingClientRect();
		const st = window.getComputedStyle(el);
		return r.width > 0 && r.height > 0 && st.visibility !== 'hidden' && st.display !== 'none';
	}`, selector)
	if err != nil {
		return false
	}
	return res.Value.Bool()
}

func hasVisibleText(page *rod.Page, text string) bool {
	res, err := page.Eval(`(needle) => {
		if (!document.body) return false;
		const txt = document.body.innerText || '';
		return txt.includes(needle);
	}`, text)
	if err != nil {
		return false
	}
	return res.Value.Bool()
}

// isPageLoggedIn checks URL redirects, visible login prompts/modals, logged-in markers, and auth cookies.
func isPageLoggedIn(page *rod.Page, spec PlatformSpec) bool {
	info, err := page.Info()
	if err != nil {
		return false
	}
	u := strings.ToLower(info.URL)
	for _, hint := range spec.LoginURLHints {
		if hint != "" && strings.Contains(u, strings.ToLower(hint)) {
			return false
		}
	}
	for _, sel := range spec.LoginSelectorHints {
		if sel != "" && hasVisibleSelector(page, sel) {
			return false
		}
	}
	for _, txt := range spec.LoginTextHints {
		if txt != "" && hasVisibleText(page, txt) {
			return false
		}
	}

	if len(spec.LoggedInSelectorHints) > 0 {
		for _, sel := range spec.LoggedInSelectorHints {
			if hasVisibleSelector(page, sel) {
				return true
			}
		}
	}

	cookies := cookieMap(page)
	hasAuthCookie := false
	for _, name := range spec.AuthCookies {
		if cookies[name] != "" {
			hasAuthCookie = true
			break
		}
	}

	if len(spec.LoggedInURLHints) > 0 {
		for _, hint := range spec.LoggedInURLHints {
			if hint != "" && strings.Contains(u, strings.ToLower(hint)) {
				return hasAuthCookie || len(spec.AuthCookies) == 0
			}
		}
		return false
	}
	return hasAuthCookie
}

func checkLoginRedirect(page *rod.Page, spec PlatformSpec) error {
	info, err := page.Info()
	if err != nil {
		return nil
	}
	u := strings.ToLower(info.URL)
	for _, hint := range spec.LoginURLHints {
		if hint != "" && strings.Contains(u, strings.ToLower(hint)) {
			return fmt.Errorf("%s 登录态已失效（被跳转到登录页），请点击账号卡片上的「重新扫码」", spec.Name)
		}
	}
	for _, sel := range spec.LoginSelectorHints {
		if sel != "" && hasVisibleSelector(page, sel) {
			return fmt.Errorf("%s 登录态已失效（出现登录验证框），请重新扫码登录", spec.Name)
		}
	}
	return nil
}

func dismissCommonPopups(page *rod.Page) {
	_ = clickVisibleButtonByText(page, []string{"我知道了", "跳过", "关闭"})
}

func firstMediaFiles(req PublishRequest) []string {
	if req.Mode == "images" && len(req.ImagePaths) > 0 {
		return req.ImagePaths
	}
	if strings.TrimSpace(req.VideoPath) != "" {
		return []string{req.VideoPath}
	}
	return req.ImagePaths
}
