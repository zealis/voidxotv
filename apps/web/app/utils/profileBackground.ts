// 个人主页背景图：预设 5 张（随仓库放在 public/backgrounds），或用户自己上传的一张。
// 后端只给「预设编号」和「自定义图的签名地址」，具体取哪个 URL 由这里统一决定，
// 免得「我」页和各创作者主页各写一套、出现同一用户两页背景不一致。

/** 预设背景张数：与后端 settings.backgroundPresets、users.background_preset 一一对应。 */
export const BACKGROUND_PRESET_COUNT = 5

/** 预设编号 → 静态资源地址；编号越界返回空串。 */
export function presetBackgroundUrl(preset?: number | null): string {
  if (!preset || preset < 1 || preset > BACKGROUND_PRESET_COUNT) return ''
  return `/backgrounds/bj-${preset}.webp`
}

/**
 * 一个用户该显示哪张背景：自定义上传优先，其次预设，都没有返回空串
 * （调用方保留默认渐变）。
 */
export function backgroundUrlOf(
  profile?: { background_url?: string; background_preset?: number } | null,
): string {
  if (!profile) return ''
  if (profile.background_url) return profile.background_url
  return presetBackgroundUrl(profile.background_preset)
}
