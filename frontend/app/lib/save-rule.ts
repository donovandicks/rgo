import type { CreateRule } from "./types.ts";
import type { ValidationError } from "./validate-rule.ts";

export type SaveRuleResponse = { id: string } | { errors: ValidationError[] };


/**
 * Saves a rule to the server.
 * @param rule The rule to save.
 * @returns A promise that resolves to a SaveRuleResponse object.
 */
export async function saveRule(rule: CreateRule): Promise<SaveRuleResponse> {
  const response = await fetch("http://localhost:9000/rules/", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ rule }),
  });

  return (await response.json()) as SaveRuleResponse;
}
