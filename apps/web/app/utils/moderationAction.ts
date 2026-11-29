export type ModerationAction = 'delete' | 'report'

export function moderationAction(viewerID: number, authorID: number, itemID: number): ModerationAction | null {
  if (itemID <= 0) return null
  if (viewerID > 0 && viewerID === authorID) return 'delete'
  return 'report'
}
