import type { Rule } from "./types.ts";

/**
 * Retrieve a list of all rules from the system.
 */
export async function listRules(): Promise<{ rules: Rule[] }> {
  const response = await fetch("/api/rules/");
  return (await response.json()) as { rules: Rule[] };
}
