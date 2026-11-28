// 播放器的音频偏好：静音开关与音量在刷新后保留（设备维度，只写 localStorage）。
//
// 为什么不能直接把「上次是有声」写进 <video muted>：浏览器只允许**静音**自动播放，
// 一上来就带声音起播会被拦（play() 直接 reject，用户看到的是黑屏/停住）。
// 所以口径是：起播永远先静音，`play` 事件真正触发后再按这里的偏好恢复有声，
// 见 useImmersivePlayer 的 play 监听。
export interface PlayerAudio {
  muted: boolean
  volume: number
}

const STORAGE_KEY = 'yj-player-audio'

/** 默认静音：与沉浸流的自动播放策略一致，新访客先出画面再自己开声音。 */
export const DEFAULT_PLAYER_AUDIO: PlayerAudio = { muted: true, volume: 1 }

export function clampVolume(value: number): number {
  if (!Number.isFinite(value)) return 1
  return Math.min(Math.max(value, 0), 1)
}

export function readPlayerAudio(): PlayerAudio {
  if (!import.meta.client) return { ...DEFAULT_PLAYER_AUDIO }
  try {
    const raw = JSON.parse(localStorage.getItem(STORAGE_KEY) || '{}') as Partial<PlayerAudio>
    return {
      muted: typeof raw.muted === 'boolean' ? raw.muted : DEFAULT_PLAYER_AUDIO.muted,
      volume: typeof raw.volume === 'number' ? clampVolume(raw.volume) : DEFAULT_PLAYER_AUDIO.volume,
    }
  } catch {
    // 隐私模式 / 脏数据：回到默认值，不影响播放。
    return { ...DEFAULT_PLAYER_AUDIO }
  }
}

export function savePlayerAudio(value: PlayerAudio): void {
  if (!import.meta.client) return
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({
      muted: !!value.muted,
      volume: clampVolume(value.volume),
    }))
  } catch { /* 隐私模式下写不进去，忽略 */ }
}
