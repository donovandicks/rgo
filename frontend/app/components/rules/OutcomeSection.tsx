import { Button } from "@/components/ui/button.tsx";
import { Input } from "@/components/ui/input.tsx";
import { TagInput } from "@/components/ui/tag-input.tsx";
import { Label } from "@/components/ui/label.tsx";
import { Plus, Trash2 } from "lucide-react";

export type OutcomeEntry = {
  id: string;
  key: string;
  values: string;
};

interface OutcomeSectionProps {
  title: string;
  description: string;
  entries: OutcomeEntry[];
  onAdd: () => void;
  onRemove: (id: string) => void;
  onUpdate: (id: string, field: "key" | "values", value: string) => void;
  placeholderKey: string;
  placeholderValue: string;
  valueClassName?: string;
}

export function OutcomeSection({
  title,
  description,
  entries,
  onAdd,
  onRemove,
  onUpdate,
  placeholderKey,
  placeholderValue,
  valueClassName,
}: OutcomeSectionProps) {
  return (
    <div className="grid gap-3">
      <div className="flex items-center justify-between">
        <div className="grid gap-1">
          <Label>{title}</Label>
          <p className="text-sm text-muted-foreground">{description}</p>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={onAdd}
        >
          <Plus className="h-3 w-3 mr-1" /> Add {title.split(" ")[0]}
        </Button>
      </div>

      {entries.length === 0 && (
        <p className="text-sm text-muted-foreground italic">
          No {title.toLowerCase()} defined.
        </p>
      )}

      {entries.map((entry) => (
        <div key={entry.id} className="flex gap-2 items-start">
          <Input
            placeholder={placeholderKey}
            value={entry.key}
            onChange={(e) =>
              onUpdate(entry.id, "key", e.target.value)}
            className="w-1/3 h-10"
          />
          <TagInput
            placeholder={placeholderValue}
            value={entry.values}
            onChange={(value) =>
              onUpdate(entry.id, "values", value)}
            className={`flex-1 ${valueClassName || ""}`}
          />
          <Button
            type="button"
            variant="ghost"
            size="icon"
            onClick={() => onRemove(entry.id)}
            className="text-destructive hover:text-destructive/90"
          >
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      ))}
    </div>
  );
}
