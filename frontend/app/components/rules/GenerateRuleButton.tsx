import { Button } from "@/components/ui/button.tsx";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea.tsx";
import { Spinner } from "@/components/ui/spinner.tsx";
import { generateRule } from "@/lib/rules/generate-rule.ts";
import { useState } from "react";
import { Sparkles } from "lucide-react";

export function GenerateRuleButton() {
  const [prompt, setPrompt] = useState<string>("");
  const [isGenerating, setIsGenerating] = useState<boolean>(false);
  const handleGenerate = async (prompt: string) => {
    setIsGenerating(true);
    const rule = await generateRule(prompt);
    console.log(rule);
    // TODO: Raise the generated rule to the page state

    // TODO: Close the dialog on successful generation
    setIsGenerating(false);
  };

  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button
          id="generate"
          type="button"
          variant="outline"
          className="hover:bg-secondary/60"
        >
          <Sparkles /> Generate
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Generate rule</DialogTitle>
          <DialogDescription>
            Use AI to generate a rule based on your description.
          </DialogDescription>
        </DialogHeader>
        <Textarea
          placeholder="Type your description here."
          onChange={(e) => setPrompt(e.target.value)}
        />
        <DialogFooter>
          <DialogClose asChild>
            <Button variant="outline">
              Cancel
            </Button>
          </DialogClose>
          <Button
            type="submit"
            disabled={isGenerating}
            onClick={async (e) => {
              e.stopPropagation();
              await handleGenerate(prompt);
            }}
          >
            {isGenerating ? <Spinner /> : undefined}
            Generate
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
