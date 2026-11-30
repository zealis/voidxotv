export type PlayReporter = (contentID: number) => void

export function createPlayReporter(send: (contentID: number) => Promise<unknown>): PlayReporter {
  const reported = new Set<number>()
  return (contentID) => {
    if (!Number.isInteger(contentID) || contentID <= 0 || reported.has(contentID)) return
    reported.add(contentID)
    void send(contentID).catch(() => { reported.delete(contentID) })
  }
}
