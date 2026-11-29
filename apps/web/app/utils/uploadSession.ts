export interface UploadSessionStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
  removeItem(key: string): void
}

export interface UploadSession {
  uploadJobId: number
  contentId: number
}

interface StoredUploadSession extends UploadSession {
  checksum: string
  fileName: string
  fileSize: number
  lastModified: number
}

const prefix = 'yj-upload-session:'

export function writeUploadSession(
  storage: UploadSessionStorage,
  checksum: string,
  file: Pick<File, 'name' | 'size' | 'lastModified'>,
  session: UploadSession,
): void {
  try {
    const value: StoredUploadSession = {
      ...session,
      checksum,
      fileName: file.name,
      fileSize: file.size,
      lastModified: file.lastModified,
    }
    storage.setItem(prefix + checksum, JSON.stringify(value))
  } catch {
    // 隐私模式或存储配额不足时，续传是不可用增强，不阻断上传。
  }
}

export function readUploadSession(
  storage: UploadSessionStorage,
  checksum: string,
  file: Pick<File, 'name' | 'size' | 'lastModified'>,
): UploadSession | null {
  try {
    const raw = storage.getItem(prefix + checksum)
    if (!raw) return null
    const value = JSON.parse(raw) as StoredUploadSession
    if (value.checksum !== checksum || value.fileName !== file.name
      || value.fileSize !== file.size || value.lastModified !== file.lastModified
      || !Number.isInteger(value.uploadJobId) || !Number.isInteger(value.contentId)) {
      return null
    }
    return { uploadJobId: value.uploadJobId, contentId: value.contentId }
  } catch {
    return null
  }
}

export function clearUploadSession(storage: UploadSessionStorage, checksum: string): void {
  try {
    storage.removeItem(prefix + checksum)
  } catch {
    // 与写入一致：清理失败不影响下一次上传。
  }
}
