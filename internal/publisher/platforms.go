package publisher

import "strings"

// PlatformSpec describes login, online auth validation, and upload routing for a platform.
type PlatformSpec struct {
	ID                    string   `json:"id"`
	Name                  string   `json:"name"`
	Group                 string   `json:"group"` // short_video | content | global
	SupportsVideo         bool     `json:"supportsVideo"`
	SupportsImages        bool     `json:"supportsImages"`
	LoginURL              string   `json:"loginURL"`
	CheckURL              string   `json:"checkURL"`
	UploadURL             string   `json:"uploadURL"`
	ImageUploadURL        string   `json:"imageUploadURL"`
	AuthCookies           []string `json:"-"`
	LoginURLHints         []string `json:"-"`
	LoginTextHints        []string `json:"-"`
	LoginSelectorHints    []string `json:"-"`
	LoggedInURLHints      []string `json:"-"`
	LoggedInSelectorHints []string `json:"-"`
}

var platformRegistry = []PlatformSpec{
	{
		ID:                 "douyin",
		Name:               "抖音",
		Group:              "short_video",
		SupportsVideo:      true,
		SupportsImages:     true,
		LoginURL:           "https://creator.douyin.com/",
		CheckURL:           "https://creator.douyin.com/creator-micro/content/upload",
		UploadURL:          "https://creator.douyin.com/creator-micro/content/upload",
		ImageUploadURL:     "https://creator.douyin.com/creator-micro/content/post/image",
		AuthCookies:        []string{"sessionid", "sessionid_ss", "sid_tt", "passport_csrf_token"},
		LoginURLHints:      []string{"/login", "sso.douyin.com"},
		LoginTextHints:     []string{"手机号登录", "扫码登录"},
		LoggedInURLHints:   []string{"creator.douyin.com/creator-micro"},
		LoginSelectorHints: []string{},
	},
	{
		ID:                 "xiaohongshu",
		Name:               "小红书",
		Group:              "short_video",
		SupportsVideo:      true,
		SupportsImages:     true,
		LoginURL:           "https://creator.xiaohongshu.com/login",
		CheckURL:           "https://creator.xiaohongshu.com/publish/publish?from=menu&target=video",
		UploadURL:          "https://creator.xiaohongshu.com/publish/publish?from=menu&target=video",
		ImageUploadURL:     "https://creator.xiaohongshu.com/publish/publish?from=menu&target=image",
		AuthCookies:        []string{"web_session", "customer-sso-sid", "access-token-creator.xiaohongshu.com"},
		LoginURLHints:      []string{"/login"},
		LoginSelectorHints: []string{`div[class*='login-box']`},
		LoggedInURLHints:   []string{"creator.xiaohongshu.com", "creator.rednote.com"},
	},
	{
		ID:                 "tencent",
		Name:               "微信视频号",
		Group:              "short_video",
		SupportsVideo:      true,
		SupportsImages:     false,
		LoginURL:           "https://channels.weixin.qq.com",
		CheckURL:           "https://channels.weixin.qq.com/platform",
		UploadURL:          "https://channels.weixin.qq.com/platform/post/create",
		AuthCookies:        []string{"sessionid", "wxuin"},
		LoginURLHints:      []string{"login.html", "/login"},
		LoginSelectorHints: []string{"div.login-qrcode-wrap", "div.qrcode-wrap", "img.qrcode"},
		LoggedInURLHints:   []string{"channels.weixin.qq.com/platform"},
	},
	{
		ID:                 "kuaishou",
		Name:               "快手",
		Group:              "short_video",
		SupportsVideo:      true,
		SupportsImages:     true,
		LoginURL:           "https://passport.kuaishou.com/pc/account/login/?sid=kuaishou.web.cp.api&callback=https%3A%2F%2Fcp.kuaishou.com%2Frest%2Finfra%2Fsts%3FfollowUrl%3Dhttps%253A%252F%252Fcp.kuaishou.com%252Farticle%252Fpublish%252Fvideo%26setRootDomain%3Dtrue",
		CheckURL:           "https://cp.kuaishou.com/article/publish/video",
		UploadURL:          "https://cp.kuaishou.com/article/publish/video",
		ImageUploadURL:     "https://cp.kuaishou.com/article/publish/video",
		AuthCookies:        []string{"kuaishou.web.cp.api_st", "passToken"},
		LoginURLHints:      []string{"passport.kuaishou.com", "/login"},
		LoginSelectorHints: []string{"main#login-form"},
		LoggedInURLHints:   []string{"cp.kuaishou.com/article"},
	},
	{
		ID:               "bilibili",
		Name:             "B站",
		Group:            "short_video",
		SupportsVideo:    true,
		SupportsImages:   false,
		LoginURL:         "https://passport.bilibili.com/login",
		CheckURL:         "https://member.bilibili.com/platform/upload/video/frame",
		UploadURL:        "https://member.bilibili.com/platform/upload/video/frame",
		AuthCookies:      []string{"SESSDATA", "bili_jct", "DedeUserID"},
		LoginURLHints:    []string{"passport.bilibili.com", "/login"},
		LoggedInURLHints: []string{"member.bilibili.com/platform"},
	},
	{
		ID:               "baijiahao",
		Name:             "百家号",
		Group:            "content",
		SupportsVideo:    true,
		SupportsImages:   false,
		LoginURL:         "https://baijiahao.baidu.com/builder/theme/bjh/login",
		CheckURL:         "https://baijiahao.baidu.com/builder/rc/home",
		UploadURL:        "https://baijiahao.baidu.com/builder/rc/edit?type=videoV2",
		AuthCookies:      []string{"BDUSS", "BDUSS_BFESS", "STOKEN"},
		LoginURLHints:    []string{"/login", "passport.baidu.com"},
		LoginTextHints:   []string{"注册/登录百家号"},
		LoggedInURLHints: []string{"baijiahao.baidu.com/builder/rc"},
	},
	{
		ID:                    "zhihu",
		Name:                  "知乎",
		Group:                 "content",
		SupportsVideo:         true,
		SupportsImages:        true,
		LoginURL:              "https://www.zhihu.com/creator",
		CheckURL:              "https://www.zhihu.com/creator",
		UploadURL:             "https://www.zhihu.com/upload-video",
		ImageUploadURL:        "https://zhuanlan.zhihu.com/write",
		AuthCookies:           []string{"z_c0"},
		LoginURLHints:         []string{"/signin", "/account/unlogin"},
		LoggedInSelectorHints: []string{".AppHeader-profileEntry img", ".AppHeader-profile"},
		LoggedInURLHints:      []string{"zhihu.com/creator", "zhihu.com/upload-video"},
	},
	{
		ID:                    "weibo",
		Name:                  "微博",
		Group:                 "content",
		SupportsVideo:         true,
		SupportsImages:        true,
		LoginURL:              "https://passport.weibo.com/sso/signin?entry=miniblog&source=miniblog&url=https%3A%2F%2Fweibo.com%2F",
		CheckURL:              "https://weibo.com/",
		UploadURL:             "https://weibo.com/upload/channel",
		ImageUploadURL:        "https://weibo.com/",
		AuthCookies:           []string{"SUB", "SUBP"},
		LoginURLHints:         []string{"newlogin", "passport.weibo.com"},
		LoggedInSelectorHints: []string{`[class*="Nav_avatar"]`, `[class*="woo-avatar"]`},
	},
	{
		ID:                 "dayu",
		Name:               "大鱼号",
		Group:              "content",
		SupportsVideo:      true,
		SupportsImages:     false,
		LoginURL:           "https://mp.dayu.com/",
		CheckURL:           "https://mp.dayu.com/dashboard/index",
		UploadURL:          "https://mp.dayu.com/dashboard/video/write",
		AuthCookies:        []string{"dayu_session", "uc_id", "_tb_token_"},
		LoginURLHints:      []string{"/login", "uop.dayu.com/cas"},
		LoginSelectorHints: []string{`iframe[src*="uop.dayu.com/cas/"]`},
		LoggedInURLHints:   []string{"mp.dayu.com/dashboard"},
	},
	{
		ID:                 "alipay",
		Name:               "支付宝生活号",
		Group:              "content",
		SupportsVideo:      true,
		SupportsImages:     false,
		LoginURL:           "https://c.alipay.com/page/portal/home",
		CheckURL:           "https://c.alipay.com/page/portal/home",
		UploadURL:          "https://c.alipay.com/page/content-creation/posts",
		AuthCookies:        []string{"ALIPAYJSESSIONID", "ctoken"},
		LoginURLHints:      []string{"/login", "auth.alipay.com"},
		LoginSelectorHints: []string{`iframe[title="login"]`},
		LoggedInURLHints:   []string{"c.alipay.com/page/"},
	},
	{
		ID:               "hupu",
		Name:             "虎扑",
		Group:            "content",
		SupportsVideo:    true,
		SupportsImages:   false,
		LoginURL:         "https://passport.hupu.com/v2/login?pcPhone=1&jumpurl=https://www.hupu.com&from=https://www.hupu.com",
		CheckURL:         "https://bbs.hupu.com/newpost?tabkey=2",
		UploadURL:        "https://bbs.hupu.com/newpost?tabkey=2",
		AuthCookies:      []string{"u", "us"},
		LoginURLHints:    []string{"passport.hupu.com", "/login"},
		LoggedInURLHints: []string{"bbs.hupu.com/newpost", "www.hupu.com"},
	},
	{
		ID:               "wechat",
		Name:             "微信公众号",
		Group:            "content",
		SupportsVideo:    false,
		SupportsImages:   true,
		LoginURL:         "https://mp.weixin.qq.com/",
		CheckURL:         "https://mp.weixin.qq.com/",
		ImageUploadURL:   "https://mp.weixin.qq.com/",
		AuthCookies:      []string{"slave_sid", "slave_user", "data_ticket"},
		LoginURLHints:    []string{"cgi-bin/loginpage", "scanlogin"},
		LoggedInURLHints: []string{"token="},
	},
	{
		ID:                    "xueqiu",
		Name:                  "雪球",
		Group:                 "content",
		SupportsVideo:         false,
		SupportsImages:        true,
		LoginURL:              "https://mp.xueqiu.com/",
		CheckURL:              "https://mp.xueqiu.com/",
		ImageUploadURL:        "https://mp.xueqiu.com/writeV2/",
		AuthCookies:           []string{"xq_a_token", "u"},
		LoginURLHints:         []string{"/account/login"},
		LoggedInSelectorHints: []string{"nav .header-user[data-id]"},
	},
	{
		ID:               "tiktok",
		Name:             "TikTok",
		Group:            "global",
		SupportsVideo:    true,
		SupportsImages:   false,
		LoginURL:         "https://www.tiktok.com/login?lang=en",
		CheckURL:         "https://www.tiktok.com/tiktokstudio/upload?lang=en",
		UploadURL:        "https://www.tiktok.com/tiktokstudio/upload?lang=en",
		AuthCookies:      []string{"sessionid", "sessionid_ss", "sid_tt"},
		LoginURLHints:    []string{"/login"},
		LoggedInURLHints: []string{"tiktok.com/tiktokstudio", "tiktok.com/creator-center"},
	},
	{
		ID:               "youtube",
		Name:             "YouTube",
		Group:            "global",
		SupportsVideo:    true,
		SupportsImages:   false,
		LoginURL:         "https://studio.youtube.com",
		CheckURL:         "https://studio.youtube.com",
		UploadURL:        "https://www.youtube.com/upload",
		AuthCookies:      []string{"SID", "HSID", "SSID", "SAPISID", "__Secure-3PSID"},
		LoginURLHints:    []string{"accounts.google.com", "/signin"},
		LoggedInURLHints: []string{"studio.youtube.com/channel"},
	},
}

// SupportedPlatforms returns a copy of all registered native Go publishing platforms.
func SupportedPlatforms() []PlatformSpec {
	out := make([]PlatformSpec, len(platformRegistry))
	copy(out, platformRegistry)
	return out
}

// NormalizePlatform maps aliases to canonical platform IDs, defaulting unknown IDs to douyin.
func NormalizePlatform(id string) string {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case "douyin", "dy":
		return "douyin"
	case "xhs", "xiaohongshu":
		return "xiaohongshu"
	case "tencent", "wx", "channels", "sph":
		return "tencent"
	case "ks", "kuaishou":
		return "kuaishou"
	case "bili", "bilibili":
		return "bilibili"
	case "bjh", "baijiahao":
		return "baijiahao"
	case "zhihu":
		return "zhihu"
	case "weibo":
		return "weibo"
	case "dayu":
		return "dayu"
	case "alipay":
		return "alipay"
	case "hupu":
		return "hupu"
	case "wechat", "mp":
		return "wechat"
	case "xueqiu":
		return "xueqiu"
	case "tk", "tiktok":
		return "tiktok"
	case "yt", "youtube":
		return "youtube"
	default:
		return "douyin"
	}
}

// GetPlatform returns the canonical PlatformSpec for id.
func GetPlatform(id string) (PlatformSpec, bool) {
	canon := NormalizePlatform(id)
	for _, spec := range platformRegistry {
		if spec.ID == canon {
			return spec, true
		}
	}
	return PlatformSpec{}, false
}
