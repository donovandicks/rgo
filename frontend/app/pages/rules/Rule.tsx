import { type CSSProperties, useState } from "react";
import { useLoaderData, useLocation, useNavigate } from "react-router";
import { AlertCircleIcon } from "lucide-react";
import type {
  CreateRule,
  Node,
  Outcome,
  Rule,
  ValidationError,
} from "@/lib/rules/types.ts";
import { validateRule } from "@/lib/rules/validate-rule.ts";
import { updateRule } from "@/lib/rules/update-rule.ts";
import { createRule } from "@/lib/rules/create-rule.ts";
import { toast } from "sonner";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert.tsx";
import { Separator } from "@/components/ui/separator.tsx";
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@/components/ui/tabs.tsx";
import { RuleEvaluations } from "@/components/rules/RuleEvaluations.tsx";
import { RuleHeader } from "@/components/rules/RuleHeader.tsx";
import { RuleConfiguration } from "@/components/rules/RuleConfiguration.tsx";
import type { OutcomeEntry } from "@/components/rules/OutcomeSection.tsx";

const tabs = [
  {
    title: "Configuration",
    value: "configuration",
    onNew: true,
    default: true,
  },
  {
    title: "Evaluations",
    value: "evaluations",
    onNew: false,
  },
  {
    title: "History",
    value: "history",
    onNew: false,
  },
] as const;

const defaultTab = tabs[0];
const isTabName = (name: string): boolean => tabs.some((t) => t.value === name);

/** Page for displaying and updating a single rule. */
export default function RulePage() {
  const { hash } = useLocation();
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
        response = await createRule(updatedRule);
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
      <RuleHeader
        isNew={isNew}
        name={name}
        onValidate={handleValidate}
        onGenerate={(rule: Rule) => {
          setName(rule.name);
          setGraph(rule.graph);
        }}
        hasErrors={errors.length > 0}
      />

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

      <Tabs
        defaultValue={defaultTab.value}
        value={isTabName(hash.slice(1)) ? hash.slice(1) : defaultTab.value}
        onValueChange={(value) => {
          // deno-lint-ignore no-window
          window.location.hash = `#${value}`;
        }}
        className="w-full"
      >
        <TabsList className="mb-4 bg-background rounded-none border-b p-0">
          {tabs.map((t) => (
            <TabsTrigger
              key={t.value}
              value={t.value}
              className="bg-background data-[state=active]:border-primary dark:data-[state=active]:border-primary h-full rounded-none border-0 border-b-2 border-transparent data-[state=active]:shadow-none"
            >
              {t.title}
            </TabsTrigger>
          ))}
        </TabsList>

        <TabsContent value="configuration">
          <RuleConfiguration
            name={name}
            setName={setName}
            active={active}
            setActive={setActive}
            graph={graph}
            setGraph={setGraph}
            staticOutcomes={staticOutcomes}
            dynamicOutcomes={dynamicOutcomes}
            addOutcomeEntry={addOutcomeEntry}
            removeOutcomeEntry={removeOutcomeEntry}
            updateOutcomeEntry={updateOutcomeEntry}
            handleSubmit={handleSubmit}
            getRule={getRuleObject}
          />
        </TabsContent>
        <TabsContent value="evaluations">
          <RuleEvaluations ruleId={rule?.id!} />
        </TabsContent>
      </Tabs>
    </div>
  );
}
