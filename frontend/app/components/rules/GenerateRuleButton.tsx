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
import { type Rule } from "@/lib/rules/types.ts";
import { useMutation, useQueryClient } from "@tanstack/react-query";

interface GenerateRuleButtonProps {
  onGenerate: (rule: Rule) => void;
}

export function GenerateRuleButton({ onGenerate }: GenerateRuleButtonProps) {
  const [hasHovered, setHasHovered] = useState<boolean>(false);
  const [prompt, setPrompt] = useState<string>("");
  const [isOpen, setIsOpen] = useState<boolean>(false);

  const queryClient = useQueryClient();

  const createMutation = useMutation({
    mutationFn: generateRule,
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ["rules"] });
      onGenerate(data);
      setIsOpen(false);
      setPrompt("");
    },
  });

  return (
    <Dialog open={isOpen}>
      <DialogTrigger asChild>
        <Button
          id="generate"
          type="button"
          variant="outline"
          className="relative overflow-hidden bg-card hover:bg-secondary/60"
          onClick={() => setIsOpen(true)}
          onMouseEnter={() => {
            setHasHovered(true);
          }}
          onMouseLeave={() => {
            setHasHovered(false);
          }}
        >
          {hasHovered && (
            <span className="absolute inset-0 block h-full w-full -skew-x-12 bg-gradient-to-r from-transparent via-red-500/20 via-yellow-500/20 via-green-500/20 via-blue-500/20 via-purple-500/20 to-transparent animate-rainbow-wipe" />
          )}
          <span className="relative z-10 flex items-center gap-2">
            <Sparkles /> Generate
          </span>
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
            <Button
              type="button"
              variant="outline"
              onClick={() => setIsOpen(false)}
            >
              Cancel
            </Button>
          </DialogClose>
          <Button
            type="submit"
            disabled={createMutation.isPending}
            onClick={(e) => {
              e.stopPropagation();
              createMutation.mutate(prompt);
            }}
          >
            {createMutation.isPending ? <Spinner /> : undefined}
            Generate
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
