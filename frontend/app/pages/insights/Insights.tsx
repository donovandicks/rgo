import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Search } from "lucide-react";

import { listInsights } from "@/lib/insights/list-insights";
import { createInsight } from "@/lib/insights/create-insight";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardFooter } from "@/components/ui/card";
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
import { Skeleton } from "../../components/ui/skeleton.tsx";
import { formatDate } from "../../lib/utils.ts";

export default function Insights() {
  const [searchQuery, setSearchQuery] = useState("");
  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [newInsightText, setNewInsightText] = useState("");

  const queryClient = useQueryClient();

  const { data: insights = [], isLoading } = useQuery({
    queryKey: ["insights"],
    queryFn: listInsights,
  });

  const createMutation = useMutation({
    mutationFn: createInsight,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["insights"] });
      setIsDialogOpen(false);
      setNewInsightText("");
    },
  });

  const filteredInsights = insights.filter((insight) =>
    insight.content.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const handleCreate = () => {
    if (!newInsightText.trim()) return;
    createMutation.mutate(newInsightText);
  };

  return (
    <div className="flex flex-col h-full space-y-6 p-8">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-3xl font-bold tracking-tight">Insights</h2>
          <p className="text-muted-foreground">
            View and manage your insights.
          </p>
        </div>
        <Dialog open={isDialogOpen} onOpenChange={setIsDialogOpen}>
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
      </div>

      <div className="relative">
        <Search className="absolute left-2 top-2.5 h-4 w-4 text-muted-foreground" />
        <Input
          placeholder="Search insights..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="pl-8"
        />
      </div>

      {isLoading
        ? <Skeleton className="grid gap-4 md:grid-cols-2 lg:grid-cols-3" />
        : (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {filteredInsights.map((insight, index) => (
              <Card key={index} className="flex flex-col">
                <CardContent>
                  <p className="whitespace-pre-wrap">{insight.content}</p>
                </CardContent>
                <CardFooter className="text-muted-foreground">
                  {formatDate(insight.createdAt)}
                </CardFooter>
              </Card>
            ))}
            {filteredInsights.length === 0 && (
              <div className="col-span-full text-center text-muted-foreground py-8">
                No insights found.
              </div>
            )}
          </div>
        )}
    </div>
  );
}
