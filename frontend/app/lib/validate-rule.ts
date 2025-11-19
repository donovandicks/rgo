import type { CreateRule } from "./types.ts";

export type ValidationError = {
  message: string;
  location: string;
  value: unknown;
};

export type ValidateRuleResponse = {
  valid: boolean;
  errors?: ValidationError[];
};

/**
 * Validates a rule.
 * @param rule The rule to validate.
 * @returns A promise that resolves to a ValidateRuleResponse object.
 */
export async function validateRule(rule: CreateRule): Promise<ValidateRuleResponse> {
  const response = await fetch("http://localhost:9000/rules/validate", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ rule }),
  });

  return (await response.json()) as ValidateRuleResponse;
}