import type { Rule } from "./types.ts";

export async function listRules(): Promise<{ rules: Rule[] }> {
  const response = await fetch("/api/rules/", {
    method: "GET",
  });

  return (await response.json()) as { rules: Rule[] };
}
