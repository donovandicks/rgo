import { Button } from "@/components/ui/button.tsx";
import { ButtonGroup } from "@/components/ui/button-group.tsx";
import { ChevronLeft, Save } from "lucide-react";
import { Link } from "react-router";
import { GenerateRuleButton } from "./GenerateRuleButton.tsx";
import { type Rule } from "@/lib/rules/types.ts";

interface RuleHeaderProps {
  isNew: boolean;
  name: string;
  onValidate: () => void;
  onGenerate: (rule: Rule) => void;
  hasErrors: boolean;
}

export function RuleHeader({
  isNew,
  name,
  onValidate,
  onGenerate,
  hasErrors,
}: RuleHeaderProps) {
  return (
    <div className="flex items-center justify-between mb-1">
      <div className="flex items-center mt-1">
        <Link to="/rules">
          <Button variant="ghost" className="rounded-full">
            <ChevronLeft />
          </Button>
        </Link>
        <h1 className="text-3xl font-bold tracking-tight">
          {isNew ? "New Rule" : name}
        </h1>
      </div>
      <div className="flex gap-2">
        <ButtonGroup>
          {isNew ? <GenerateRuleButton onGenerate={onGenerate} /> : undefined}
          <Button
            id="validate"
            type="button"
            variant="outline"
            onClick={onValidate}
            className="bg-card hover:bg-secondary/60"
          >
            Validate
          </Button>
        </ButtonGroup>
        <Button
          id="submit"
          type="submit"
          form="rule-config-form"
          disabled={hasErrors}
        >
          <Save className="mr-1 h-4 w-4" />
          {isNew ? "Create Rule" : "Save Changes"}
        </Button>
      </div>
    </div>
  );
}
