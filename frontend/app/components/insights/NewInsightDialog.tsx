import { Plus } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea";
import { Spinner } from "@/components/ui/spinner.tsx";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createInsight } from "../../lib/insights/create-insight.ts";

interface NewInsightDialogProps {
  isOpen: boolean;
  onOpenChange: (value: boolean) => void;
  newInsightText: string;
  setNewInsightText: (value: string) => void;
}

export function NewInsightDialog(
  { isOpen, onOpenChange, newInsightText, setNewInsightText }:
    NewInsightDialogProps,
) {
  const queryClient = useQueryClient();

  const createMutation = useMutation({
    mutationFn: createInsight,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["insights"] });
      onOpenChange(false);
      setNewInsightText("");
    },
  });

  const handleCreate = () => {
    if (!newInsightText.trim()) return;
    createMutation.mutate(newInsightText);
  };

  return (
    <Dialog open={isOpen} onOpenChange={onOpenChange}>
      <DialogTrigger asChild>
        <Button>
          <Plus className="mr-2 h-4 w-4" /> New
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add New Insight</DialogTitle>
        </DialogHeader>
        <div className="py-4">
          <Textarea
            placeholder="Enter your insight here..."
            value={newInsightText}
            onChange={(e) => setNewInsightText(e.target.value)}
            className="min-h-[100px]"
          />
        </div>
        <DialogFooter>
          <DialogClose asChild>
            <Button variant="outline">Cancel</Button>
          </DialogClose>
          <Button
            onClick={handleCreate}
            disabled={createMutation.isPending}
          >
            {createMutation.isPending ? <Spinner /> : undefined}
            Submit
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
