import { Checkbox } from "@/components/ui/checkbox.tsx";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field.tsx";
import { Input } from "@/components/ui/input.tsx";
import { Label } from "@/components/ui/label.tsx";
import { NodeForm } from "@/components/rules/NodeForm.tsx";
import { type OutcomeEntry, OutcomeSection } from "./OutcomeSection.tsx";
import type { CreateRule, Node } from "@/lib/rules/types.ts";
import { TestSection } from "./TestSection.tsx";
import { Separator } from "../ui/separator.tsx";

interface RuleConfigurationProps {
  name: string;
  setName: (name: string) => void;
  active: boolean;
  setActive: (active: boolean) => void;
  graph: Node;
  setGraph: (graph: Node) => void;
  staticOutcomes: OutcomeEntry[];
  dynamicOutcomes: OutcomeEntry[];
  addOutcomeEntry: (type: "static" | "dynamic") => void;
  removeOutcomeEntry: (type: "static" | "dynamic", id: string) => void;
  updateOutcomeEntry: (
    type: "static" | "dynamic",
    id: string,
    field: "key" | "values",
    value: string,
  ) => void;
  handleSubmit: (e: React.FormEvent) => void;
  getRule: () => CreateRule;
}

export function RuleConfiguration({
  name,
  setName,
  active,
  setActive,
  graph,
  setGraph,
  staticOutcomes,
  dynamicOutcomes,
  addOutcomeEntry,
  removeOutcomeEntry,
  updateOutcomeEntry,
  handleSubmit,
  getRule,
}: RuleConfigurationProps) {
  return (
    <form id="rule-config-form" onSubmit={handleSubmit} className="grid gap-8">
      <FieldGroup className="grid grid-cols-4 gap-4">
        <Field className="col-span-2 grid gap-2">
          <FieldLabel htmlFor="name">Rule Name</FieldLabel>
          <Input
            id="name"
            value={name}
            onChange={(e) =>
              setName(e.target.value)}
            placeholder="e.g. Premium User Discount"
            required
            className="max-w-480px bg-card"
          />
        </Field>
        <div className="col-span-1">{/* Spacer */}</div>
        <div className="col-span-1 flex flex-col justify-end items-end">
          <div className="flex items-center hover:bg-accent/50 rounded-lg border p-2 space-x-2 h-10">
            <FieldLabel htmlFor="active">Active</FieldLabel>
            <Checkbox
              id="active"
              checked={active}
              onCheckedChange={(checked) =>
                setActive(checked as boolean)}
            />
          </div>
        </div>
      </FieldGroup>

      <div className="grid gap-2 border rounded-lg p-6 bg-card shadow-sm border-t-4 border-t-blue-500">
        <Label className="text-lg font-semibold mb-2">
          Conditions
        </Label>
        <NodeForm node={graph} onChange={setGraph} isRoot />
      </div>

      <div className="grid gap-4 border rounded-lg p-6 bg-card shadow-sm border-t-4 border-t-purple-500">
        <Label className="text-lg font-semibold mb-2">
          Outcomes
        </Label>

        {/* Static Outcomes */}
        <OutcomeSection
          title="Static Outcomes"
          description="Strictly defined values (e.g. discount: 10%, countries: US, CA)"
          entries={staticOutcomes}
          onAdd={() =>
            addOutcomeEntry("static")}
          onRemove={(id) => removeOutcomeEntry("static", id)}
          onUpdate={(id, field, value) =>
            updateOutcomeEntry("static", id, field, value)}
          placeholderKey="Key (e.g. discount)"
          placeholderValue="Values (comma separated)"
        />

        <Separator className="my-2" />

        {/* Dynamic Outcomes */}
        <OutcomeSection
          title="Dynamic Outcomes"
          description="Values are Golang templates (e.g. discount: {{ .Discount }}%)"
          entries={dynamicOutcomes}
          onAdd={() => addOutcomeEntry("dynamic")}
          onRemove={(id) => removeOutcomeEntry("dynamic", id)}
          onUpdate={(id, field, value) =>
            updateOutcomeEntry("dynamic", id, field, value)}
          placeholderKey="Key (e.g. discount)"
          placeholderValue="Values (comma separated templates)"
          valueClassName="font-mono text-sm"
        />
      </div>

      <div className="grid gap-2 border rounded-lg p-6 bg-card shadow-sm border-t-4 border-t-green-500">
        <Label className="text-lg font-semibold mb-2">
          Test
        </Label>
        <TestSection getRule={getRule} />
      </div>
    </form>
  );
}
