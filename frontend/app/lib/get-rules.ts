import type { Rule } from "./types.ts";

export async function listRules(): Promise<{ rules: Rule[] }> {
  const response = await fetch("http://localhost:9000/rules/", {
    method: "GET",
  });

  return (await response.json()) as { rules: Rule[] };
}
