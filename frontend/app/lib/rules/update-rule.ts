import type { CreateRule, ValidationError } from "./types.ts";

export type UpdateRuleResponse = { id: string } | { errors: ValidationError[] };

/**
 * Updates a rule on the server.
 * @param id The ID of the rule to update.
 * @param rule The rule data to update.
 * @returns A promise that resolves to a UpdateRuleResponse object.
 */
export async function updateRule(
  id: string,
  rule: CreateRule,
): Promise<UpdateRuleResponse> {
  const response = await fetch(`http://localhost:9000/rules/${id}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ rule }),
  });

  return (await response.json()) as UpdateRuleResponse;
}
