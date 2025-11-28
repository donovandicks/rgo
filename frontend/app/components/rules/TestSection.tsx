import { useState } from "react";
import { Editor } from "@monaco-editor/react";
import { CheckCircleIcon, PlayIcon, XCircleIcon } from "lucide-react";
import { Button } from "@/components/ui/button.tsx";
import { ButtonGroup } from "@/components/ui/button-group.tsx";
import { Label } from "@/components/ui/label.tsx";
import { Spinner } from "@/components/ui/spinner.tsx";
import {
  type EvalResult,
  evalRule,
  type EvalTrace,
} from "@/lib/rules/eval-rule.ts";
import type { CreateRule } from "@/lib/rules/types.ts";
import { toast } from "sonner";
import { parse as parseYAML, stringify as stringifyYAML } from "@std/yaml";

interface TestSectionProps {
  getRule: () => CreateRule;
}

export function TestSection({ getRule }: TestSectionProps) {
  const [input, setInput] = useState("{\n  \n}");
  const [result, setResult] = useState<EvalResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [language, setLanguage] = useState<"json" | "yaml">("json");

  const handleTest = async () => {
    setLoading(true);
    setResult(null);
    try {
      let data;
      try {
        data = language === "json" ? JSON.parse(input) : parseYAML(input);
      } catch (_) {
        toast.error("Invalid input");
        setLoading(false);
        return;
      }

      const rule = getRule();
      const evalResult = await evalRule(rule, data);
      setResult(evalResult);
    } catch (error) {
      console.error("Failed to evaluate rule", error);
      toast.error("Failed to evaluate rule");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="grid grid-cols-2 gap-4 h-[500px]">
      <div className="flex flex-col gap-2 h-full">
        <div className="flex justify-between items-center">
          <Label
            htmlFor="editor"
            className="text-sm font-medium text-muted-foreground"
          >
            Input Data
          </Label>
          <div className="flex items-center gap-2">
            <ButtonGroup>
              <Button
                size="sm"
                className={language === "json"
                  ? "bg-secondary text-secondary-foreground"
                  : ""}
                variant="outline"
                type="button"
                onClick={(e) => {
                  e.stopPropagation();
                  if (input && language !== "json") {
                    setInput(JSON.stringify(parseYAML(input), null, 2));
                  }
                  setLanguage("json");
                }}
              >
                JSON
              </Button>
              <Button
                size="sm"
                className={language === "yaml"
                  ? "bg-secondary text-secondary-foreground"
                  : ""}
                variant="outline"
                type="button"
                onClick={(e) => {
                  e.stopPropagation();
                  if (input && language !== "yaml") {
                    setInput(stringifyYAML(JSON.parse(input), { indent: 2 }));
                  }
                  setLanguage("yaml");
                }}
              >
                YAML
              </Button>
            </ButtonGroup>
            <Button
              size="sm"
              onClick={handleTest}
              disabled={loading}
              type="button"
            >
              {loading ? <Spinner /> : <PlayIcon className="mr-2 h-4 w-4" />}
              Test
            </Button>
          </div>
        </div>
        <div
          id="editor"
          className="border rounded-md overflow-hidden flex-grow"
        >
          <Editor
            height="100%"
            defaultLanguage={language}
            language={language}
            value={input}
            onChange={(value: string | undefined) => setInput(value ?? "")}
            options={{
              minimap: { enabled: false },
              scrollBeyondLastLine: false,
              fontSize: 14,
            }}
          />
        </div>
      </div>

      <div className="flex flex-col gap-2 h-full overflow-hidden">
        <Label className="text-sm font-medium text-muted-foreground">
          Results
        </Label>
        <div className="border rounded-md p-4 h-full overflow-auto bg-muted/20">
          {!result && !loading && (
            <div className="flex items-center justify-center h-full text-muted-foreground">
              Run a test to see results
            </div>
          )}

          {loading && (
            <div className="flex items-center justify-center h-full text-muted-foreground">
              Evaluating...
            </div>
          )}

          {result && (
            <div className="space-y-6">
              <div className="flex items-center gap-2">
                {result.passed
                  ? <CheckCircleIcon className="text-green-500 h-6 w-6" />
                  : <XCircleIcon className="text-red-500 h-6 w-6" />}
                <span className="text-lg font-semibold">
                  {result.passed ? "Passed" : "Failed"}
                </span>
                <span className="text-sm text-muted-foreground ml-auto">
                  {result.latency.toFixed(2)}ms
                </span>
              </div>

              {result.outcome && (
                <div>
                  <h4 className="font-medium mb-2">Outcome</h4>
                  <pre className="bg-background p-2 rounded border text-sm overflow-x-auto">
                    {JSON.stringify(result.outcome, null, 2)}
                  </pre>
                </div>
              )}

              {result.traces && result.traces.length > 0 && (
                <div>
                  <h4 className="font-medium mb-2">Traces</h4>
                  <div className="space-y-2">
                    {result.traces.map((trace, i) => (
                      <TraceItem key={i} trace={trace} />
                    ))}
                  </div>
                </div>
              )}

              {result.errors && result.errors.length > 0 && (
                <div>
                  <h4 className="font-medium mb-2 text-destructive">Errors</h4>
                  <ul className="list-disc pl-4 text-destructive text-sm">
                    {result.errors.map((err, i) => <li key={i}>{err}</li>)}
                  </ul>
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function TraceItem({ trace }: { trace: EvalTrace }) {
  return (
    <div
      className={`p-3 rounded border ${
        trace.result
          ? "bg-green-500/10 border-green-500/20"
          : "bg-red-500/10 border-red-500/20"
      }`}
    >
      <div className="flex items-center justify-between mb-1">
        <span className="font-mono text-sm font-medium">{trace.attribute}</span>
        <span
          className={`text-xs px-2 py-0.5 rounded-full ${
            trace.result
              ? "bg-green-500/20 text-green-700 dark:text-green-300"
              : "bg-red-500/20 text-red-700 dark:text-red-300"
          }`}
        >
          {trace.result ? "Match" : "No Match"}
        </span>
      </div>
      <div className="text-sm grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
        <span className="text-muted-foreground">Operator:</span>
        <span className="font-mono">{trace.operation}</span>

        <span className="text-muted-foreground">Expected:</span>
        <span className="font-mono">{String(trace.testValue)}</span>

        <span className="text-muted-foreground">Actual:</span>
        <span className="font-mono">{String(trace.actualValue)}</span>
      </div>
    </div>
  );
}
