import type { Rule } from "./types.ts";

/**
 * Get an individual rule by its ID.
 *
 * @param id - The ID of the rule.
 * @returns The Rule data from the system.
 */
export async function getRule(id: string): Promise<Rule> {
  const response = await fetch(`/api/rules/${id}`);
  return ((await response.json()) as { rule: Rule }).rule;
}
