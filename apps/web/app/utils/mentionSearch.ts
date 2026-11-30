export interface MentionUser {
  id: number
  handle: string
  display_name: string
  avatar_url?: string
  verified_creator?: boolean
}

export type MentionSearch = ((
  query: string,
  onResult: (items: MentionUser[], query: string) => void,
  onError?: (error: unknown, query: string) => void,
) => void) & { cancel: () => void }

export function createMentionSearch(
  fetchItems: (query: string) => Promise<MentionUser[]>,
  delay = 200,
): MentionSearch {
  let timer: ReturnType<typeof setTimeout> | null = null
  let sequence = 0

  const search = ((query, onResult, onError) => {
    if (timer) clearTimeout(timer)
    const current = ++sequence
    timer = setTimeout(async () => {
      timer = null
      if (current !== sequence) return
      try {
        const items = await fetchItems(query)
        if (current === sequence) onResult(items, query)
      } catch (error) {
        if (current === sequence) onError?.(error, query)
      }
    }, delay)
  }) as MentionSearch

  search.cancel = () => {
    sequence += 1
    if (timer) clearTimeout(timer)
    timer = null
  }
  return search
}
