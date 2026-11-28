export class AsyncGuard {
  private active = true
  private token = 0

  begin(): number {
    if (!this.active) return -1
    this.token += 1
    return this.token
  }

  isActive(): boolean {
    return this.active
  }

  isCurrent(ticket: number): boolean {
    return this.active && ticket === this.token
  }

  dispose(): void {
    this.active = false
    this.token += 1
  }
}
