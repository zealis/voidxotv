import { describe, expect, it } from 'vitest'
import { runIndependentSteps } from '../app/utils/draftRestore'

describe('runIndependentSteps', () => {
  it('前一步失败仍执行后续步骤并返回失败名称', async () => {
    let galleryRestored = false
    const failures = await runIndependentSteps([
      { name: '话题', run: async () => { throw new Error('topics unavailable') } },
      { name: '图集', run: async () => { galleryRestored = true } },
    ])
    expect(galleryRestored).toBe(true)
    expect(failures).toEqual(['话题'])
  })

  it('全部成功时返回空数组', async () => {
    const failures = await runIndependentSteps([
      { name: '话题', run: async () => {} },
      { name: '图集', run: async () => {} },
    ])
    expect(failures).toEqual([])
  })
})
