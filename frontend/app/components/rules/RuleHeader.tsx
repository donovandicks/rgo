import { Button } from "@/components/ui/button.tsx";
import { ChevronLeft, Save } from "lucide-react";
import { Link } from "react-router";

interface RuleHeaderProps {
  isNew: boolean;
  name: string;
  onValidate: () => void;
  hasErrors: boolean;
}

export function RuleHeader({
  isNew,
  name,
  onValidate,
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
        <Button
          id="validate"
          type="button"
          variant="secondary"
          onClick={onValidate}
          className="hover:bg-secondary/60"
        >
          Validate
        </Button>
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
