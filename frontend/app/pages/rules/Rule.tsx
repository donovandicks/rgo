import { type CSSProperties, useState } from "react";
import { useLoaderData, useNavigate } from "react-router";
import { Button } from "@/components/ui/button.tsx";
import { AlertCircleIcon, ChevronLeft, Plus, Save, Trash2 } from "lucide-react";
import { Input } from "@/components/ui/input.tsx";
import { Label } from "@/components/ui/label.tsx";
import { Checkbox } from "@/components/ui/checkbox.tsx";
import type {
  CreateRule,
  Node,
  Outcome,
  Rule,
  ValidationError,
} from "@/lib/rules/types.ts";
import { NodeForm } from "@/components/rules/NodeForm.tsx";
import { validateRule } from "@/lib/rules/validate-rule.ts";
import { updateRule } from "@/lib/rules/update-rule.ts";
import { saveRule } from "@/lib/rules/save-rule.ts";
import { toast } from "sonner";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field.tsx";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert.tsx";
import { Separator } from "@/components/ui/separator.tsx";
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@/components/ui/tabs.tsx";
import { RuleEvaluations } from "@/components/rules/RuleEvaluations.tsx";
import { Link } from "react-router";

type OutcomeEntry = {
  id: string;
  key: string;
  values: string;
};

/** Page for displaying and updating a single rule. */
export default function RulePage() {
  const navigate = useNavigate();
  const data = useLoaderData() as { rule: Rule } | undefined;
  const rule = data?.rule;
  const isNew = !rule;

  const [name, setName] = useState(rule?.name ?? "");
  const [active, setActive] = useState(rule?.active ?? true);
  const [graph, setGraph] = useState<Node>(
    rule?.graph ?? {
      condition: {
        attribute: "",
        operation: "equals",
        testValue: "",
      },
    },
  );
  const [errors, setErrors] = useState<ValidationError[]>([]);

  // Helper to convert Outcome object to OutcomeEntry array
  const toEntries = (record?: Record<string, string[]>): OutcomeEntry[] => {
    if (!record) return [];
    return Object.entries(record).map(([key, values]) => ({
      id: crypto.randomUUID(),
      key,
      values: values.join(", "),
    }));
  };

  // State for structured outcome form
  const [staticOutcomes, setStaticOutcomes] = useState<OutcomeEntry[]>(() =>
    toEntries(rule?.outcome?.static)
  );
  const [dynamicOutcomes, setDynamicOutcomes] = useState<OutcomeEntry[]>(() =>
    toEntries(rule?.outcome?.dynamic)
  );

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
      list.map((e) => (e.id === id ? { ...e, [field]: value } : e));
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
        staticObj[item.key.trim()] = item.values
          .split(",")
          .map((v) => v.trim())
          .filter((v) => v !== "");
      }
    });

    const dynamicObj: Record<string, string[]> = {};
    dynamicOutcomes.forEach((item) => {
      if (item.key.trim()) {
        dynamicObj[item.key.trim()] = item.values
          .split(",")
          .map((v) => v.trim())
          .filter((v) => v !== "");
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

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrors([]);
    const updatedRule = getRuleObject();

    try {
      let response;
      if (isNew) {
        response = await saveRule(updatedRule);
      } else {
        response = await updateRule(rule.id, updatedRule);
      }

      if ("errors" in response) {
        setErrors(response.errors);
        toast.error(isNew ? "Failed to create rule" : "Failed to update rule");
      } else {
        toast.success(
          isNew ? "Rule created successfully" : "Rule updated successfully",
        );
        if (isNew && "id" in response) {
          navigate(`/rules/${response.id}`);
        }
      }
    } catch (error) {
      console.error(
        isNew ? "Failed to create rule" : "Failed to update rule",
        error,
      );
      toast.error(isNew ? "Failed to create rule" : "Failed to update rule");
      setErrors([
        {
          message: isNew
            ? "Failed to create rule. Please try again."
            : "Failed to update rule. Please try again.",
          location: "submit",
          value: null,
        },
      ]);
    }
  };

  const handleValidate = async () => {
    setErrors([]);
    const currentRule = getRuleObject();

    try {
      const { valid, errors: validationErrors } = await validateRule(
        currentRule,
      );
      if (!valid && validationErrors) {
        toast.error("Invalid rule", {
          style: {
            "--normal-bg": "var(--background)",
            "--normal-text": "var(--destructive)",
            "--normal-border": "var(--destructive)",
          } as CSSProperties,
        });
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
    <div className="container mx-auto py-8 w-full">
      <div className="flex items-center justify-between mb-1">
        <div className="flex items-center mt-1">
          <Link to="/rules">
            <Button
              variant="ghost"
              className="rounded-full"
            >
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
            onClick={handleValidate}
            className="hover:bg-secondary/60"
          >
            Validate
          </Button>
          <Button
            id="submit"
            type="submit"
            form="rule-config-form"
            disabled={errors.length > 0}
          >
            <Save className="mr-2 h-4 w-4" />
            {isNew ? "Create Rule" : "Save Changes"}
          </Button>
        </div>
      </div>

      {errors.length > 0 && (
        <Alert variant="destructive" className="bg-destructive/15 p-4 mb-4">
          <AlertCircleIcon />
          <AlertTitle>Failed to validate rule</AlertTitle>
          <AlertDescription>
            <ul className="list-disc pl-4 space-y-1">
              {errors.map((error, index) => (
                <li key={index}>
                  <span className="font-semibold">{error.location}:</span>{" "}
                  {error.message}
                </li>
              ))}
            </ul>
          </AlertDescription>
        </Alert>
      )}

      <Separator className="mb-6" />

      <Tabs defaultValue="configuration" className="w-full">
        <TabsList className="mb-4">
          <TabsTrigger value="configuration">Configuration</TabsTrigger>
          {!isNew && <TabsTrigger value="evaluations">Evaluations</TabsTrigger>}
        </TabsList>

        <TabsContent value="configuration">
          <form
            id="rule-config-form"
            onSubmit={handleSubmit}
            className="grid gap-8"
          >
            <FieldGroup className="grid grid-cols-4 gap-4">
              <Field className="col-span-2 grid gap-2">
                <FieldLabel htmlFor="name">Rule Name</FieldLabel>
                <Input
                  id="name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="e.g. Premium User Discount"
                  required
                  className="max-w-480px"
                />
              </Field>
              <div className="col-span-1">{/* Spacer */}</div>
              <div className="col-span-1 flex flex-col justify-end items-end">
                <div className="flex items-center hover:bg-accent/50 rounded-lg border p-2 space-x-2 h-10">
                  <FieldLabel htmlFor="active">Active</FieldLabel>
                  <Checkbox
                    id="active"
                    checked={active}
                    onCheckedChange={(checked) => setActive(checked as boolean)}
                  />
                </div>
              </div>
            </FieldGroup>

            <div className="grid gap-2">
              <Label className="text-lg font-semibold">
                Rule Logic (Graph)
              </Label>
              <div className="border rounded-lg p-6 bg-card">
                <NodeForm node={graph} onChange={setGraph} isRoot />
              </div>
            </div>

            <div className="grid gap-4 border rounded-lg p-6 bg-card">
              <h3 className="text-lg font-semibold">Outcomes</h3>

              {/* Static Outcomes */}
              <div className="grid gap-3">
                <div className="flex items-center justify-between">
                  <div className="grid gap-1">
                    <Label>Static Outcomes</Label>
                    <p className="text-sm text-muted-foreground">
                      Strictly defined values (e.g. discount: 10%, countries:
                      US, CA)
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
              <div className="grid gap-3 mt-4">
                <div className="flex items-center justify-between">
                  <div className="grid gap-1">
                    <Label>Dynamic Outcomes</Label>
                    <p className="text-sm text-muted-foreground">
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
          </form>
        </TabsContent>
        <TabsContent value="evaluations">
          <RuleEvaluations />
        </TabsContent>
      </Tabs>
    </div>
  );
}
