import { describe, expect, it } from 'vitest'
import { detectMentionQuery, replaceMentionQuery } from '../app/utils/mentionQuery'

describe('detectMentionQuery', () => {
  it('识别行首与空格后的 @', () => {
    expect(detectMentionQuery('@', 1)).toEqual({ start: 0, end: 1, query: '' })
    expect(detectMentionQuery('hello @34', 9)).toEqual({ start: 6, end: 9, query: '34' })
  })

  it('识别中文与 emoji 后的 @', () => {
    const chinese = '你好@34'
    const emoji = '🙂@abc'
    expect(detectMentionQuery(chinese, chinese.length)).toEqual({ start: 2, end: chinese.length, query: '34' })
    expect(detectMentionQuery(emoji, emoji.length)).toEqual({ start: 2, end: emoji.length, query: 'abc' })
  })

  it('识别中文昵称 query', () => {
    const text = '@张三'
    expect(detectMentionQuery(text, text.length)).toEqual({ start: 0, end: text.length, query: '张三' })
  })

  it('识别正文中间的光标前 query', () => {
    const text = '前缀 @34 后缀'
    expect(detectMentionQuery(text, 6)).toEqual({ start: 3, end: 6, query: '34' })
  })

  it('不把邮箱或英文单词内的 @ 当作提及', () => {
    expect(detectMentionQuery('a@b.com', 7)).toBeNull()
    expect(detectMentionQuery('hello@34', 8)).toBeNull()
  })

  it('游标不在 query 末尾或 query 超过 32 字符时忽略', () => {
    expect(detectMentionQuery('@3434', 3)).toBeNull()
    expect(detectMentionQuery('@' + 'a'.repeat(33), 34)).toBeNull()
  })
})

describe('replaceMentionQuery', () => {
  it('插入规范 handle 并保留后续正文', () => {
    const text = '你好 @34 后缀'
    expect(replaceMentionQuery(text, 3, 6, '000034')).toEqual({
      text: '你好 @000034 后缀',
      cursor: 10,
    })
  })

  it('已有空白时不重复补空格', () => {
    const text = '@34 后续'
    expect(replaceMentionQuery(text, 0, 3, '000034')).toEqual({
      text: '@000034 后续',
      cursor: 7,
    })
  })
})
