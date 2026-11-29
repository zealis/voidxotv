import { describe, expect, it } from 'vitest'
import { sha256Hex, sha256File } from '../app/utils/sha256'

describe('sha256Hex', () => {
  it('匹配标准空字符串与 abc 向量', async () => {
    await expect(sha256Hex(new TextEncoder().encode(''))).resolves.toBe('e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855')
    await expect(sha256Hex(new TextEncoder().encode('abc'))).resolves.toBe('ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad')
  })
})

describe('sha256File', () => {
  it('按 Blob 分块计算完整文件哈希', async () => {
    await expect(sha256File(new Blob(['abc']))).resolves.toBe('ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad')
  })
})
