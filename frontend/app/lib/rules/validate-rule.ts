import type { CreateRule } from "./types.ts";
import type { ValidationError } from "./types.ts";

export type ValidateRuleResponse =
  | { valid: true }
  | { valid: false; errors: ValidationError[] };

/**
 * Validates a rule.
 *
 * @param rule The rule to validate.
 * @returns The results of the validation, including a list of errors if invalid.
 */
export async function validateRule(
  rule: CreateRule,
): Promise<ValidateRuleResponse> {
  const response = await fetch("/api/rules/validate", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ rule }),
  });

  return (await response.json()) as ValidateRuleResponse;
}
