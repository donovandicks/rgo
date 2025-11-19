import type { Rule } from "./types.ts";

export async function getRule(id: string): Promise<Rule> {
  const response = await fetch(`http://localhost:9000/rules/${id}`, {
    method: "GET",
  });

  return ((await response.json()) as { rule: Rule }).rule;
}
