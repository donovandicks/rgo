import type { CreateRule, ValidationError } from "./types.ts";

export type CreateRuleResponse = { id: string } | { errors: ValidationError[] };

/**
 * Create a new rule in the system.
 *
 * @param rule The rule to create.
 * @returns Either the ID of the created rule or a list of validation errors.
 */
export async function createRule(
  rule: CreateRule,
): Promise<CreateRuleResponse> {
  const response = await fetch("/api/rules/", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ rule }),
  });

  return (await response.json()) as CreateRuleResponse;
}
