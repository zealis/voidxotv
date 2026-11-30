export interface MentionQuery {
  start: number
  end: number
  query: string
}

export function detectMentionQuery(text: string, cursor: number): MentionQuery | null {
  const offset = Math.max(0, Math.min(cursor, text.length))
  const before = text.slice(0, offset)
  const start = before.lastIndexOf('@')
  if (start < 0) return null
  if (/[a-zA-Z0-9_]/.test(before[start - 1] || '')) return null
  const query = before.slice(start + 1)
  if (query.includes('@') || /\s/.test(query) || Array.from(query).length > 32) return null
  if (text[offset] && !/\s/.test(text[offset])) return null
  return { start, end: offset, query }
}

export function replaceMentionQuery(
  text: string,
  start: number,
  end: number,
  handle: string,
): { text: string; cursor: number } {
  const prefix = text.slice(0, start)
  const suffix = text.slice(end)
  const canonical = handle.trim().replace(/^@/, '')
  const insertion = `@${canonical}${/\s/.test(text[end] || '') ? '' : ' '}`
  return { text: prefix + insertion + suffix, cursor: start + insertion.length }
}
