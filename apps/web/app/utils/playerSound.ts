export function shouldRecoverMutedPlayback(paused: boolean, pausedByUser: boolean): boolean {
  return paused && !pausedByUser
}
