// 人机验证的「入口判定」——唯一会进首屏的验证相关代码。
//
// 口径：表单提交一律先原样发出。只有服务端回 `captcha_required`（说明后台确实开着），
// 才动态加载真正的验证实现（useCaptcha → 弹窗组件 → 四家服务商脚本）。
// 关闭人机验证的站点因此只多这几十行判定，不下载任何验证代码、不发探测请求。
//
// 命名刻意不带服务商名：技术栈探测器会把 JS 内容里的 hcaptcha / geetest 字样
// 当成「这个站用了那家服务」，函数名里再带一次等于自己报上去。
import type { CaptchaPayload } from './useCaptcha'

/** 服务端要求人机验证时的错误码（见后端 `captcha_required`）。 */
export function needsHumanCheck(error: unknown): boolean {
  return (error as { code?: string } | null)?.code === 'captcha_required'
}

/**
 * 包一次表单提交：正常路径零额外开销；被要求验证时加载弹窗，
 * 拿到结果后把同一份输入原样重试一次。
 * `run` 必须可以安全重放。
 */
export async function submitWithHumanCheck<T>(
  run: (payload?: CaptchaPayload) => Promise<T>,
): Promise<T> {
  try {
    return await run()
  } catch (error) {
    if (!needsHumanCheck(error)) throw error
    // 动态 import：这一段（含弹窗与四家挂载逻辑）只在真的要验证时下载。
    const { useCaptcha } = await import('./useCaptcha')
    const payload = await useCaptcha().prompt()
    if (!payload) throw new Error('已取消安全验证')
    return await run(payload)
  }
}
