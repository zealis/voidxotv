import { describe, expect, it } from 'vitest'
import { shouldRecoverMutedPlayback } from '../app/utils/playerSound'

describe('shouldRecoverMutedPlayback', () => {
  it('浏览器拦下带声音播放时允许退回静音续播', () => {
    expect(shouldRecoverMutedPlayback(true, false)).toBe(true)
  })

  it('用户主动暂停时不能自动续播', () => {
    expect(shouldRecoverMutedPlayback(true, true)).toBe(false)
  })

  it('视频仍在播放时不需要恢复', () => {
    expect(shouldRecoverMutedPlayback(false, false)).toBe(false)
    expect(shouldRecoverMutedPlayback(false, true)).toBe(false)
  })
})
