import { useState } from "react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "../ui/dialog.tsx";
import { Button } from "../ui/button.tsx";
import { Plus } from "lucide-react";
import { Input } from "../ui/input.tsx";
import { Label } from "../ui/label.tsx";
import { Checkbox } from "../ui/checkbox.tsx";
import { Textarea } from "../ui/textarea.tsx";
import type { CreateRule, Node, Outcome } from "@/lib/rules/types.ts";
import { NodeForm } from "./NodeForm.tsx";
import { validateRule } from "@/lib/rules/validate-rule.ts";
import type { ValidationError } from "@/lib/rules/types.ts";
import { saveRule } from "@/lib/rules/save-rule.ts";
import { toast } from "sonner";

const INITIAL_NODE: Node = {
  condition: {
    attribute: "",
    operation: "equals",
    testValue: "",
  },
};

const INITIAL_OUTCOME: Outcome = {
  static: {},
  dynamic: {},
};

export default function NewRuleDialog() {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [active, setActive] = useState(true);
  const [graph, setGraph] = useState<Node>(INITIAL_NODE);
  const [outcomeJson, setOutcomeJson] = useState(
    JSON.stringify(INITIAL_OUTCOME, null, 2),
  );
  const [errors, setErrors] = useState<ValidationError[]>([]);

  const getRuleObject = (): CreateRule | null => {
    try {
      const outcome = JSON.parse(outcomeJson);
      return {
        name,
        active,
        graph,
        outcome,
      };
    } catch (error) {
      console.error("Invalid JSON for outcome", error);
      setErrors([
        {
          message: "Invalid JSON for outcome",
          location: "outcome",
          value: outcomeJson,
        },
      ]);
      return null;
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrors([]);
    const newRule = getRuleObject();
    if (!newRule) return;

    try {
      const response = await saveRule(newRule);
      if ("errors" in response) {
        setErrors(response.errors);
      } else {
        console.log("Rule created with ID:", response.id);
        setOpen(false);
        // Reset form
        setName("");
        setActive(true);
        setGraph(INITIAL_NODE);
        setOutcomeJson(JSON.stringify(INITIAL_OUTCOME, null, 2));
        setErrors([]);
      }
    } catch (error) {
      console.error("Failed to save rule", error);
      setErrors([
        {
          message: "Failed to save rule. Please try again.",
          location: "submit",
          value: null,
        },
      ]);
    }
  };

  const handleValidate = async () => {
    setErrors([]);
    const newRule = getRuleObject();
    if (!newRule) return;

    try {
      const { valid, errors: validationErrors } = await validateRule(newRule);
      if (!valid && validationErrors) {
        toast.error("Invalid rule");
        setErrors(validationErrors);
      } else {
        toast.success("Valid rule");
      }
    } catch (error) {
      console.error("Failed to validate rule", error);
      setErrors([
        {
          message: "Failed to validate rule. Please try again.",
          location: "validate",
          value: null,
        },
      ]);
    }
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button variant="outline">
          <Plus className="mr-2 h-4 w-4" />
          New Rule
        </Button>
      </DialogTrigger>
      <DialogContent className="max-w-7xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Create New Rule</DialogTitle>
        </DialogHeader>

        {errors.length > 0 && (
          <div className="bg-destructive/15 text-destructive p-3 rounded-md text-sm">
            <ul className="list-disc pl-4 space-y-1">
              {errors.map((error, index) => (
                <li key={index}>
                  <span className="font-semibold">{error.location}:</span>{" "}
                  {error.message}
                </li>
              ))}
            </ul>
          </div>
        )}

        <form onSubmit={handleSubmit} className="grid gap-6 py-4">
          <div className="grid grid-cols-4 gap-2">
            <div className="col-span-3 grid gap-2">
              <Label htmlFor="name">Rule Name</Label>
              <Input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="e.g. Premium User Discount"
                required
              />
            </div>

            <div className="col-span-1 flex flex-col justify-end">
              <div className="flex items-center space-x-2 h-9">
                <Checkbox
                  id="active"
                  checked={active}
                  onCheckedChange={(checked) => setActive(checked as boolean)}
                />
                <Label htmlFor="active">Active</Label>
              </div>
            </div>
          </div>

          <div className="grid gap-2">
            <Label>Rule Logic (Graph)</Label>
            <NodeForm node={graph} onChange={setGraph} isRoot />
          </div>

          <div className="grid gap-2">
            <Label htmlFor="outcome">Outcome (JSON)</Label>
            {/* TODO: Fix this to be the proper form */}
            <Textarea
              id="outcome"
              value={outcomeJson}
              onChange={(e) => setOutcomeJson(e.target.value)}
              className="font-mono text-sm"
              rows={5}
            />
          </div>

          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => setOpen(false)}
            >
              Cancel
            </Button>
            <Button type="button" variant="secondary" onClick={handleValidate}>
              Validate
            </Button>
            <Button type="submit" disabled={errors.length > 0}>Save</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
