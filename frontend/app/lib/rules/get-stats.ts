/** Evaluation statistics for a specific rule over a time window. */
export type StatItem = {
  /** RFC3339 Timestamp starting the evaluation window. */
  windowStart: string;
  /** RFC3339 Timestamp ending the evaluation window. */
  windowEnd: string;
  /** Number of times this rule was executed in the window. */
  execCount: number;
  /** Number of executions that passed. */
  passCount: number;
  /** Number of executions that failed.  */
  failCount: number;
  /** Average evaluation latency during the window in microseconds. */
  averageLatency: number;
};

/**
 * Retrieve evaluation statistics for a specific rule.
 *
 * @param id - The ID of the rule to get stats for.
 * @returns A list of evaluation statistics over time for the rule.
 */
export async function getRuleStats(id: string): Promise<StatItem[]> {
  const response = await fetch(`/api/rules/${id}/stats`);
  if (!response.ok) {
    throw new Error(`Failed to fetch stats for rule ${id}`);
  }

  return (await response.json() as { stats: StatItem[] }).stats;
}
