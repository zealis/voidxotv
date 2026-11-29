import { describe, expect, it } from 'vitest'
import { fontLicenseEntries } from '../app/utils/fontLicenses'

describe('font license entries', () => {
  it('包含两款字体的完整版权与许可信息', () => {
    expect(fontLicenseEntries.map((entry) => entry.id)).toEqual(['harmonyos-sans', 'douyin-sans'])

    const harmony = fontLicenseEntries[0]!
    expect(harmony.copyright).toContain('Huawei Device Co., Ltd.')
    expect(harmony.licenseName).toContain('HarmonyOS Sans Fonts License Agreement')
    expect(harmony.licenseText).toContain('YOU may not make any modifications')
    expect(harmony.licenseText).toContain('retain the copyright notice and this Agreement')
    expect(harmony.officialSource).toBe('https://developer.huawei.com/consumer/cn/design/resource')

    const douyin = fontLicenseEntries[1]!
    expect(douyin.copyright).toContain('Beijing Founder Electronics Co.,Ltd.')
    expect(douyin.licenseName).toContain('SIL Open Font License 1.1')
    expect(douyin.licenseText).toContain('PERMISSION & CONDITIONS')
    expect(douyin.licenseText).toContain('must be distributed entirely under this license')
    expect(douyin.officialSource).toContain('mp.weixin.qq.com')
  })

  it('明确字体文件来自第三方镜像', () => {
    expect(fontLicenseEntries.every((entry) => entry.mirrorNote.includes('cdn.xrbk.cn'))).toBe(true)
    expect(fontLicenseEntries.every((entry) => entry.mirrorNote.includes('非官方源'))).toBe(true)
  })
})
