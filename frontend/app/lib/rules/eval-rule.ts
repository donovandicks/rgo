import type { Condition, CreateRule, Outcome } from "./types.ts";

/** Trace containing evaluation results for an individual condition. */
export type EvalTrace = Condition & {
  /** The actual test value retrieved from the input data. */
  actualValue: unknown;
  /** The result of this condition's evaluation on the input data. */
  result: boolean;
};

/** Total result of a rule evaluation. */
export type EvalResult = {
  /** Whether the data passed rule evaluation. */
  passed: boolean;
  /** Any outcomes that will be associated with the result. */
  outcome: Outcome;
  /** The time it took to evaluate. */
  latency: number;
  /** A plaintext explanation of the evaluation result. Optional. */
  explanation?: string;
  /** A list of errors encountered during evaluation. Optional. */
  errors?: string[];
  /** A list of individual condition results that led to the final result. */
  traces: EvalTrace[];
};

/**
 * Evaluate a rule against a set of data.
 *
 * @param rule A rule to evaluate.
 * @param data The data to evaluate the rule against.
 * @returns The result of the evaluation.
 */
export async function evalRule(
  rule: CreateRule,
  data: Record<string, unknown>,
): Promise<EvalResult> {
  const endpoint = "/api/rules/evaluate";
  const payload: { data: Record<string, unknown>; rules: CreateRule[] } = {
    data,
    rules: [rule],
  };
  const response = await fetch(endpoint, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  });

  if (!response.ok) {
    throw new Error(`Failed to evaluate rule: ${response.statusText}`);
  }

  const { results } = await response.json() as { results: EvalResult[] };
  return results[0];
}
