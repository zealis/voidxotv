import { createSHA256 } from 'hash-wasm'

const CHUNK_BYTES = 1024 * 1024

export async function sha256Hex(data: Uint8Array): Promise<string> {
  const hasher = await createSHA256()
  hasher.init()
  hasher.update(data)
  return hasher.digest('hex')
}

export async function sha256File(file: Blob): Promise<string> {
  const hasher = await createSHA256()
  hasher.init()
  for (let offset = 0; offset < file.size; offset += CHUNK_BYTES) {
    const end = Math.min(offset + CHUNK_BYTES, file.size)
    const chunk = new Uint8Array(await file.slice(offset, end).arrayBuffer())
    hasher.update(chunk)
    if (offset % (CHUNK_BYTES * 8) === 0) {
      await new Promise<void>((resolve) => setTimeout(resolve, 0))
    }
  }
  return hasher.digest('hex')
}
