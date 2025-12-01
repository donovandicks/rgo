import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Search } from "lucide-react";
import { listInsights } from "@/lib/insights/list-insights";
import { Skeleton } from "@/components/ui/skeleton.tsx";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group.tsx";
import { NewInsightDialog } from "@/components/insights/NewInsightDialog.tsx";
import { deleteInsight } from "@/lib/insights/delete-insights.ts";
import { ButtonGroup } from "../../components/ui/button-group.tsx";
import { QueryInsightDialog } from "../../components/insights/QueryInsightDialog.tsx";
import { InsightCard } from "../../components/insights/InsightCard.tsx";

export default function Insights() {
  const [searchQuery, setSearchQuery] = useState<string>("");
  const [isDialogOpen, setIsDialogOpen] = useState<boolean>(false);
  const [newInsightText, setNewInsightText] = useState<string>("");

  const { data: insights = [], isLoading, refetch } = useQuery({
    staleTime: 1 * 60 * 60 * 1000,
    queryKey: ["insights"],
    queryFn: () => listInsights(),
  });

  const queryClient = useQueryClient();
  const deleteMut = useMutation({
    mutationFn: deleteInsight,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["insights"] });
    },
  });

  const filteredInsights = insights.filter((insight) =>
    insight.content.toLowerCase().includes(searchQuery.toLowerCase())
  );

  return (
    <div className="flex flex-col h-full space-y-6 p-8">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-3xl font-bold tracking-tight">Insights</h2>
          <p className="text-muted-foreground">
            View and manage your insights.
          </p>
        </div>
        <ButtonGroup>
          <QueryInsightDialog />
          <NewInsightDialog
            isOpen={isDialogOpen}
            onOpenChange={setIsDialogOpen}
            newInsightText={newInsightText}
            setNewInsightText={setNewInsightText}
          />
        </ButtonGroup>
      </div>
      <InputGroup>
        <InputGroupInput
          placeholder="Search insights..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key !== "Enter") return;
            refetch();
          }}
        />
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
      </InputGroup>

      {isLoading
        ? <Skeleton className="grid gap-4 md:grid-cols-2 lg:grid-cols-3" />
        : (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {filteredInsights.map((insight, index) => (
              <InsightCard key={index} insight={insight} onDelete={deleteMut} />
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
