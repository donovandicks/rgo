import { useLoaderData } from "react-router";
import type { Rule } from "@/lib/rules/types.ts";

/** Page for displaying a single rule. */
export default function RulePage() {
  const { rule } = useLoaderData() as { rule: Rule };

  console.log(rule);

  return (
    <div>
      <h1>{rule.name}</h1>
    </div>
  );
}
