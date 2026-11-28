import { describe, expect, it } from 'vitest'
import { canWriteContentLabels, contentLabelName, contentLabelPatch, mergeDetailTags } from '../app/composables/useFeed'

describe('mergeDetailTags', () => {
  it('合并数据库标签与简介 hashtag，去重后最多展示 8 个', () => {
    const got = mergeDetailTags(
      ['城市', '夜景'],
      '文案 #夜景 #深夜 #城市 #a #b #c #d #e #f',
    )
    expect(got).toEqual(['#城市', '#夜景', '#深夜', '#a', '#b', '#c', '#d', '#e'])
  })

  it('数据库标签为空时保留历史简介标签', () => {
    expect(mergeDetailTags([], '只有 #深夜散步')).toEqual(['#深夜散步'])
  })
})

describe('contentLabelName', () => {
  it('空 slug 与未知 slug 不显示名称', () => {
    const options = [{ slug: 'ai_generated', name: '内容由AI生成', position: 10 }]
    expect(contentLabelName(options, '')).toBe('')
    expect(contentLabelName(options, 'missing')).toBe('')
  })

  it('有效 slug 返回对应名称', () => {
    const options = [{ slug: 'ai_generated', name: '内容由AI生成', position: 10 }]
    expect(contentLabelName(options, 'ai_generated')).toBe('内容由AI生成')
  })
})

describe('draft declaration hydration', () => {
  it('新草稿可以在声明选项就绪前保存当前单选值', () => {
    expect(canWriteContentLabels(null, 'idle')).toBe(true)
    expect(contentLabelPatch(null, 'idle', 'ai_generated')).toEqual({ label_slug: 'ai_generated' })
  })

  it('已有草稿在声明读取中或失败时禁止写入，避免空值覆盖', () => {
    expect(canWriteContentLabels(12, 'loading')).toBe(false)
    expect(canWriteContentLabels(12, 'error')).toBe(false)
    expect(contentLabelPatch(12, 'loading', '')).toEqual({})
    expect(contentLabelPatch(12, 'error', '')).toEqual({})
  })

  it('声明读取完成后才发送当前选择', () => {
    expect(canWriteContentLabels(12, 'ready')).toBe(true)
    expect(contentLabelPatch(12, 'ready', 'marketing')).toEqual({ label_slug: 'marketing' })
  })

  it('空串表示清空声明', () => {
    expect(contentLabelPatch(12, 'ready', '')).toEqual({ label_slug: '' })
  })
})
