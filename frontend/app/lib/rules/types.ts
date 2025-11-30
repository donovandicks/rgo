/** Defines outcomes of the rule for successful evaluations. */
export type Outcome = {
  /**
   * Static properties are strictly defined by the user with a key
   * mapping to a list of values, e.g. { "discount": ["10%"], "countries": ["US", "CA"] }
   */
  static: Record<string, string[]>;
  /*
   * Dynamic properties are similarly defined by the user but the
   * values are valid Golang templates, e.g. { "discount": ["{{ .Discount }}%"], "countries": ["{{ .Country }}"] }
   */
  dynamic: Record<string, string[]>;
};

export const Operations = {
  equals: "Equals",
  notEquals: "Not Equals",
  oneOf: "One of",
  allOf: "All of",
  exists: "Exists",
  notExists: "Does not Exist",
} as const;

export type OpName = keyof typeof Operations;
export type OpDispayName = typeof Operations[OpName];

export type Condition = {
  attribute: string;
  operation: OpName;
  testValue: string | number | readonly string[] | undefined;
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
  /** UUID identifying the rule */
  id: string;
  /** Hash of the graph */
  hash: string;
  /** User-defined name for the rule */
  name: string;
  /** Condition graph defining the rule logic. */
  graph: Node;
  /** Version of this instance of the rule. */
  version: string;
  /** Whether the rule is active for evaluation. */
  active?: boolean;
  /** Business outcomes for the rule. */
  outcome?: Outcome;
  /** When the rule was created. RFC3339. */
  createdAt: string;
  /** When the rule was updated. RFC3339. */
  updatedAt: string;
};

export type CreateRule = Pick<Rule, "name" | "graph" | "active" | "outcome">;

export const isExistingRule = (rule: Rule | CreateRule): rule is Rule => {
  return (rule as Rule).id !== undefined;
};

export type ValidationError = {
  message: string;
  location: string;
  value: unknown;
};
