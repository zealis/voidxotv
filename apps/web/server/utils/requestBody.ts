export class RequestBodyTooLargeError extends Error {
  constructor() {
    super('request body exceeds limit')
    this.name = 'RequestBodyTooLargeError'
  }
}

export async function readBodyWithLimit(
  stream: AsyncIterable<Buffer | string>,
  maxBytes: number,
): Promise<Buffer> {
  const chunks: Buffer[] = []
  let total = 0
  for await (const chunk of stream) {
    const buffer = Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk)
    total += buffer.length
    if (total > maxBytes) throw new RequestBodyTooLargeError()
    chunks.push(buffer)
  }
  return Buffer.concat(chunks, total)
}
