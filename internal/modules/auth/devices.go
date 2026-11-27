package auth

import "strings"

// describeDevice 把 User-Agent 归纳成设备管理列表的两列文案。
// 粒度刻意粗：设备到「系统 + 形态」，浏览器到「厂商产品」，解析不出就给未知兜底
// （设计稿口径：Windows 电脑 / 未知设备 · Google Chrome / 其他浏览器）。
func describeDevice(userAgent string) (device string, browser string) {
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "windows"):
		device = "Windows 电脑"
	case strings.Contains(ua, "android"):
		device = "Android 手机"
	case strings.Contains(ua, "iphone"):
		device = "iPhone"
	case strings.Contains(ua, "ipad"):
		device = "iPad"
	case strings.Contains(ua, "mac os") || strings.Contains(ua, "macintosh"):
		device = "Mac 电脑"
	case strings.Contains(ua, "linux"):
		device = "Linux 电脑"
	default:
		device = "未知设备"
	}
	switch {
	case strings.Contains(ua, "edg/"):
		browser = "Microsoft Edge"
	case strings.Contains(ua, "opr/") || strings.Contains(ua, "opera"):
		browser = "Opera"
	case strings.Contains(ua, "firefox"):
		browser = "Firefox"
	case strings.Contains(ua, "chrome/") || strings.Contains(ua, "crios/"):
		browser = "Google Chrome"
	case strings.Contains(ua, "safari"):
		browser = "Safari"
	default:
		browser = "其他浏览器"
	}
	return device, browser
}
