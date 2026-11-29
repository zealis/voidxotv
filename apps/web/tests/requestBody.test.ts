import { Readable } from 'node:stream'
import { describe, expect, it } from 'vitest'
import { readBodyWithLimit, RequestBodyTooLargeError } from '../server/utils/requestBody'

function streamOf(chunks: Array<Buffer | string>): AsyncIterable<Buffer | string> {
  return Readable.from(chunks)
}

describe('readBodyWithLimit', () => {
  it('按二进制读取限额内的请求体', async () => {
    const body = await readBodyWithLimit(streamOf([Buffer.from([0, 1, 2]), Buffer.from([3, 4])]), 5)
    expect([...body]).toEqual([0, 1, 2, 3, 4])
  })

  it('chunked 请求超过限额时抛出 413 错误', async () => {
    await expect(readBodyWithLimit(streamOf(['12345', '67890']), 8)).rejects.toBeInstanceOf(RequestBodyTooLargeError)
  })

  it('允许恰好等于限额的请求体', async () => {
    const body = await readBodyWithLimit(streamOf(['1234', '5678']), 8)
    expect(body.toString()).toBe('12345678')
  })
})
