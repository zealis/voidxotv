import { describe, expect, it } from 'vitest'
import { clearUploadSession, readUploadSession, writeUploadSession } from '../app/utils/uploadSession'

class MemoryStorage {
  private values = new Map<string, string>()
  getItem(key: string) { return this.values.get(key) ?? null }
  setItem(key: string, value: string) { this.values.set(key, value) }
  removeItem(key: string) { this.values.delete(key) }
}

const file = { name: 'clip.mp4', size: 1234, lastModified: 99 }
const checksum = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'

describe('uploadSession', () => {
  it('写入后可恢复同一文件的上传会话', () => {
    const storage = new MemoryStorage()
    writeUploadSession(storage, checksum, file, { uploadJobId: 7, contentId: 8 })
    expect(readUploadSession(storage, checksum, file)).toEqual({ uploadJobId: 7, contentId: 8 })
  })

  it('文件指纹或内容不匹配时忽略旧会话', () => {
    const storage = new MemoryStorage()
    writeUploadSession(storage, checksum, file, { uploadJobId: 7, contentId: 8 })
    expect(readUploadSession(storage, checksum, { ...file, size: 9999 })).toBeNull()
    expect(readUploadSession(storage, 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', file)).toBeNull()
  })

  it('可以清除会话', () => {
    const storage = new MemoryStorage()
    writeUploadSession(storage, checksum, file, { uploadJobId: 7, contentId: 8 })
    clearUploadSession(storage, checksum)
    expect(readUploadSession(storage, checksum, file)).toBeNull()
  })
})
