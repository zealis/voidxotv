import { describe, expect, it } from 'vitest'
import { tagSearchPath } from '../app/composables/useFeed'

describe('tagSearchPath', () => {
  it('去掉 # 并编码中文标签', () => {
    expect(tagSearchPath('#夜街')).toBe('/search?q=%E5%A4%9C%E8%A1%97')
  })

  it('兼容没有 # 的标签', () => {
    expect(tagSearchPath('music')).toBe('/search?q=music')
  })

  it('空标签回退到搜索页', () => {
    expect(tagSearchPath('#')).toBe('/search')
  })
})
