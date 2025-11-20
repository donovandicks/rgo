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
import { Label } from "@/components/ui/label.tsx";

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
    <div className="grid gap-4 border p-4 rounded-md">
      <div className="grid grid-cols-3 gap-4">
        <div className="grid gap-2">
          <Label htmlFor="attribute">Attribute</Label>
          <Input
            id="attribute"
            value={condition.attribute}
            onChange={(e) => handleChange("attribute", e.target.value)}
            placeholder="e.g. user.age"
          />
        </div>
        <div className="grid gap-2">
          <Label htmlFor="operation">Operation</Label>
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
        </div>
        {condition.operation === "exists" || condition.operation === "notExists"
          ? undefined
          : (
            <div className="grid gap-2">
              <Label htmlFor="testValue">Test Value</Label>
              <Input
                id="testValue"
                value={condition.testValue}
                onChange={(e) => handleChange("testValue", e.target.value)}
                placeholder="Value"
              />
            </div>
          )}
      </div>
    </div>
  );
}
