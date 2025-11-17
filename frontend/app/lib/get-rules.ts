export type Outcome = {
  static: Record<string, string[]>;
  dynamic: Record<string, string[]>;
};

export type OpName =
  | "equals"
  | "notEquals"
  | "oneOf"
  | "allOf"
  | "exists"
  | "notExists";

export type Condition = {
  attribute: string;
  operation: OpName;
  // deno-lint-ignore no-explicit-any
  testValue: any;
};

export type Edges = {
  kind: "and" | "or";
  nodes: Node[];
};

export type Node = {
  condition: Condition;
  edges?: Edges;
};

export type Rule = {
  id: string;
  hash: string;
  name: string;
  graph: undefined;
  active?: boolean;
  outcome?: Outcome;
};

export async function listRules(): Promise<{ rules: Rule[] }> {
  const response = await fetch("http://localhost:9000/rules/", {
    method: "GET",
  });

  return (await response.json()) as { rules: Rule[] };
}
