import { useState } from "react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "../ui/dialog.tsx";
import { Button } from "../ui/button.tsx";
import { Plus, Trash2 } from "lucide-react";
import { Input } from "../ui/input.tsx";
import { Label } from "../ui/label.tsx";
import { Checkbox } from "../ui/checkbox.tsx";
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

type OutcomeEntry = {
  id: string;
  key: string;
  values: string;
};

export default function NewRuleDialog() {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [active, setActive] = useState(true);
  const [graph, setGraph] = useState<Node>(INITIAL_NODE);

  // State for structured outcome form
  const [staticOutcomes, setStaticOutcomes] = useState<OutcomeEntry[]>([]);
  const [dynamicOutcomes, setDynamicOutcomes] = useState<OutcomeEntry[]>([]);

  const [errors, setErrors] = useState<ValidationError[]>([]);

  const addOutcomeEntry = (type: "static" | "dynamic") => {
    const newEntry: OutcomeEntry = {
      id: crypto.randomUUID(),
      key: "",
      values: "",
    };
    if (type === "static") {
      setStaticOutcomes([...staticOutcomes, newEntry]);
    } else {
      setDynamicOutcomes([...dynamicOutcomes, newEntry]);
    }
  };

  const removeOutcomeEntry = (type: "static" | "dynamic", id: string) => {
    if (type === "static") {
      setStaticOutcomes(staticOutcomes.filter((e) => e.id !== id));
    } else {
      setDynamicOutcomes(dynamicOutcomes.filter((e) => e.id !== id));
    }
  };

  const updateOutcomeEntry = (
    type: "static" | "dynamic",
    id: string,
    field: "key" | "values",
    value: string,
  ) => {
    const updater = (list: OutcomeEntry[]) =>
      list.map((e) => e.id === id ? { ...e, [field]: value } : e);
    if (type === "static") {
      setStaticOutcomes(updater(staticOutcomes));
    } else {
      setDynamicOutcomes(updater(dynamicOutcomes));
    }
  };

  const getOutcomeObject = (): Outcome => {
    const staticObj: Record<string, string[]> = {};
    staticOutcomes.forEach((item) => {
      if (item.key.trim()) {
        staticObj[item.key.trim()] = item.values.split(",").map((v) => v.trim())
          .filter((v) => v !== "");
      }
    });

    const dynamicObj: Record<string, string[]> = {};
    dynamicOutcomes.forEach((item) => {
      if (item.key.trim()) {
        dynamicObj[item.key.trim()] = item.values.split(",").map((v) =>
          v.trim()
        ).filter((v) => v !== "");
      }
    });

    return {
      static: staticObj,
      dynamic: dynamicObj,
    };
  };

  const getRuleObject = (): CreateRule => {
    return {
      name,
      active,
      graph,
      outcome: getOutcomeObject(),
    };
  };

  const resetForm = () => {
    setName("");
    setActive(true);
    setGraph(INITIAL_NODE);
    setStaticOutcomes([]);
    setDynamicOutcomes([]);
    setErrors([]);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrors([]);
    const newRule = getRuleObject();

    try {
      const response = await saveRule(newRule);
      if ("errors" in response) {
        setErrors(response.errors);
      } else {
        console.log("Rule created with ID:", response.id);
        setOpen(false);
        resetForm();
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
    <Dialog
      open={open}
      onOpenChange={(val) => {
        setOpen(val);
        if (!val) resetForm();
      }}
    >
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

          <div className="grid gap-4 border rounded-md p-4">
            <h3 className="font-semibold">Outcomes</h3>

            {/* Static Outcomes */}
            <div className="grid gap-2">
              <div className="flex items-center justify-between">
                <div className="grid gap-1">
                  <Label>Static Outcomes</Label>
                  <p className="text-xs text-muted-foreground">
                    Strictly defined values (e.g. discount: 10%, countries: US,
                    CA)
                  </p>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => addOutcomeEntry("static")}
                >
                  <Plus className="h-3 w-3 mr-1" /> Add Static
                </Button>
              </div>

              {staticOutcomes.length === 0 && (
                <p className="text-sm text-muted-foreground italic">
                  No static outcomes defined.
                </p>
              )}

              {staticOutcomes.map((entry) => (
                <div key={entry.id} className="flex gap-2 items-start">
                  <Input
                    placeholder="Key (e.g. discount)"
                    value={entry.key}
                    onChange={(e) =>
                      updateOutcomeEntry(
                        "static",
                        entry.id,
                        "key",
                        e.target.value,
                      )}
                    className="w-1/3"
                  />
                  <Input
                    placeholder="Values (comma separated)"
                    value={entry.values}
                    onChange={(e) =>
                      updateOutcomeEntry(
                        "static",
                        entry.id,
                        "values",
                        e.target.value,
                      )}
                    className="flex-1"
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() =>
                      removeOutcomeEntry("static", entry.id)}
                    className="text-destructive hover:text-destructive/90"
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                </div>
              ))}
            </div>

            {/* Dynamic Outcomes */}
            <div className="grid gap-2 mt-2">
              <div className="flex items-center justify-between">
                <div className="grid gap-1">
                  <Label>Dynamic Outcomes</Label>
                  <p className="text-xs text-muted-foreground">
                    Values are Golang templates (e.g. discount:{" "}
                    {"{{ .Discount }}%"})
                  </p>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => addOutcomeEntry("dynamic")}
                >
                  <Plus className="h-3 w-3 mr-1" /> Add Dynamic
                </Button>
              </div>

              {dynamicOutcomes.length === 0 && (
                <p className="text-sm text-muted-foreground italic">
                  No dynamic outcomes defined.
                </p>
              )}

              {dynamicOutcomes.map((entry) => (
                <div key={entry.id} className="flex gap-2 items-start">
                  <Input
                    placeholder="Key (e.g. discount)"
                    value={entry.key}
                    onChange={(e) =>
                      updateOutcomeEntry(
                        "dynamic",
                        entry.id,
                        "key",
                        e.target.value,
                      )}
                    className="w-1/3"
                  />
                  <Input
                    placeholder="Values (comma separated templates)"
                    value={entry.values}
                    onChange={(e) =>
                      updateOutcomeEntry(
                        "dynamic",
                        entry.id,
                        "values",
                        e.target.value,
                      )}
                    className="flex-1 font-mono text-sm"
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() =>
                      removeOutcomeEntry("dynamic", entry.id)}
                    className="text-destructive hover:text-destructive/90"
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                </div>
              ))}
            </div>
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
