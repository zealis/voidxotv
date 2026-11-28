// 「安全验证」弹窗的样式。
//
// 为什么不在 CaptchaDialog.vue 里写 <style scoped>：Nuxt 开发模式会把全图组件的
// scoped 样式作为独立的 <link> 列进每个页面的 SSR 输出，关闭人机验证的站点也会
// 因此请求一条 `CaptchaDialog.vue?type=style`；生产构建里它虽然是随 chunk 走的
// 独立 CSS，但同样与「关闭时零加载」的目标不符。
//
// 改成字符串后，样式随 CaptchaDialog 的异步 chunk 一起下发，只有弹窗真要打开时
// 才注入 <head>（组件卸载时 useHead 会自动移除）。类名统一 captcha- 前缀，
// 全局唯一，不需要 scoped 属性做隔离。
export const CAPTCHA_CSS = `
.captcha-mask {
  position: fixed;
  inset: 0;
  z-index: 80;
  display: grid;
  place-items: center;
  padding: 16px;
  background: rgba(6, 6, 10, 0.62);
  backdrop-filter: blur(2px);
}
/* 白卡：四家的组件本身都是浅色底，套深色壳会显得割裂。 */
.captcha-card {
  width: min(420px, calc(100vw - 32px));
  box-sizing: border-box;
  padding: 20px 22px 16px;
  border-radius: 16px;
  background: #fff;
  color: #18181b;
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.36);
}
.captcha-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.captcha-head h2 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
  letter-spacing: 0.01em;
}
.captcha-close {
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: #71717a;
  font-size: 20px;
  line-height: 1;
  cursor: pointer;
}
.captcha-close:hover { background: #f4f4f5; color: #18181b; }
.captcha-tip {
  margin: 8px 0 16px;
  font-size: 13px;
  line-height: 1.6;
  color: #52525b;
}
.captcha-host {
  display: grid;
  place-items: center;
  gap: 8px;
  min-height: 78px;
}
.captcha-mount { display: grid; place-items: center; }
.captcha-loading { font-size: 13px; color: #71717a; }
.captcha-error {
  margin: 10px 0 0;
  font-size: 12px;
  color: #c8322b;
}
.captcha-retry {
  margin-left: 8px;
  padding: 0;
  border: 0;
  background: transparent;
  color: #c8322b;
  font-size: 12px;
  text-decoration: underline;
  text-underline-offset: 2px;
  cursor: pointer;
}
.captcha-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 14px;
}
.captcha-brand {
  font-size: 11px;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: #a1a1aa;
}
.captcha-cancel {
  border: 0;
  background: transparent;
  color: #52525b;
  font-size: 12px;
  cursor: pointer;
}
.captcha-cancel:hover { color: #18181b; }
`
