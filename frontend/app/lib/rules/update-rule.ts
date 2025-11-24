import type { CreateRule, ValidationError } from "./types.ts";

export type UpdateRuleResponse = { id: string } | { errors: ValidationError[] };

/**
 * Update an existing rule in the system.
 *
 * @param id The ID of the rule to update.
 * @param rule The rule data to update.
 *
 * @returns The ID of the rule if sucessful, otherwise a list of validation errors.
 */
export async function updateRule(
  id: string,
  rule: CreateRule,
): Promise<UpdateRuleResponse> {
  const response = await fetch(`/api/rules/${id}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ rule }),
  });

  return (await response.json()) as UpdateRuleResponse;
}
