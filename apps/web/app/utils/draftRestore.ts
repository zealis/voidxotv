export interface DraftRestoreStep {
  name: string
  run: () => void | Promise<void>
}

export async function runIndependentSteps(steps: DraftRestoreStep[]): Promise<string[]> {
  const failures: string[] = []
  for (const step of steps) {
    try {
      await step.run()
    } catch {
      failures.push(step.name)
    }
  }
  return failures
}
