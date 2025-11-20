import { Operations } from "@/lib/rules/types.ts";
import type { Condition, OpName } from "@/lib/rules/types.ts";
import { Input } from "@/components/ui/input.tsx";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select.tsx";
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldSet,
} from "@/components/ui/field.tsx";

interface ConditionFormProps {
  condition: Condition;
  onChange: (condition: Condition) => void;
}

export function ConditionForm({ condition, onChange }: ConditionFormProps) {
  // deno-lint-ignore no-explicit-any
  const handleChange = (field: keyof Condition, value: any) => {
    onChange({ ...condition, [field]: value });
  };

  return (
    <FieldSet className="grid gap-4 border p-4 rounded-md">
      <FieldGroup className="grid grid-cols-3 gap-4">
        <Field className="grid gap-2">
          <FieldLabel htmlFor="attribute">Attribute</FieldLabel>
          <Input
            id="attribute"
            value={condition.attribute}
            onChange={(e) => handleChange("attribute", e.target.value)}
            placeholder="e.g. user.age"
          />
        </Field>
        <Field className="grid gap-2">
          <FieldLabel htmlFor="operation">Operation</FieldLabel>
          <Select
            value={condition.operation}
            onValueChange={(value) =>
              handleChange("operation", value as OpName)}
          >
            <SelectTrigger id="operation" className="w-full">
              <SelectValue placeholder="Select operation" />
            </SelectTrigger>
            <SelectContent>
              {Object.entries(Operations).map(([opName, displayName]) => (
                <SelectItem key={opName} value={opName}>
                  {displayName}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>
        {condition.operation === "exists" || condition.operation === "notExists"
          ? undefined
          : (
            <Field className="grid gap-2">
              <FieldLabel htmlFor="testValue">Test Value</FieldLabel>
              <Input
                id="testValue"
                value={condition.testValue}
                onChange={(e) => handleChange("testValue", e.target.value)}
                placeholder="Value"
              />
            </Field>
          )}
      </FieldGroup>
    </FieldSet>
  );
}
