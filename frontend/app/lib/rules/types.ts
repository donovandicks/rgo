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
  graph: Node;
  active?: boolean;
  outcome?: Outcome;
};

export type CreateRule = Pick<Rule, "name" | "graph" | "active" | "outcome">;

export type ValidationError = {
  message: string;
  location: string;
  value: unknown;
};
