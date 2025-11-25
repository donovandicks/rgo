import type { Rule } from "./types.ts";

/**
 * Use AI to generate a new rule based on a given prompt.
 *
 * @param prompt - The user prompt describing their desired rule.
 * @returns The generated rule.
 */
export async function generateRule(prompt: string): Promise<Rule> {
  const response = await fetch("/api/rules/generate", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ prompt }),
  });

  return (await response.json() as { rule: Rule }).rule;
}
