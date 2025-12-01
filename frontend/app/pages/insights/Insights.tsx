import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Search, Trash2 } from "lucide-react";
import { listInsights } from "@/lib/insights/list-insights";
import { formatDate } from "@/lib/utils.ts";
import { Card, CardContent, CardFooter } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton.tsx";
import { ButtonGroup } from "@/components/ui/button-group.tsx";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group.tsx";
import { NewInsightDialog } from "@/components/insights/NewInsightDialog.tsx";
import { Button } from "@/components/ui/button.tsx";
import { deleteInsight } from "../../lib/insights/delete-insights.ts";
import { Spinner } from "../../components/ui/spinner.tsx";

export default function Insights() {
  const [searchQuery, setSearchQuery] = useState<string>("");
  const [isDialogOpen, setIsDialogOpen] = useState<boolean>(false);
  const [newInsightText, setNewInsightText] = useState<string>("");
  const [searchMode, setSearchMode] = useState<"Filter" | "Query">("Filter");

  const queryClient = useQueryClient();

  const { data: insights = [], isLoading, refetch } = useQuery({
    staleTime: 1 * 60 * 60 * 1000,
    enabled: searchMode === "Filter",
    queryKey: ["insights", searchQuery || "unfiltered"],
    queryFn: () => listInsights(searchMode === "Filter" ? "" : searchQuery),
  });

  const deleteMut = useMutation({
    mutationFn: deleteInsight,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["insights"] });
    },
  });

  const filteredInsights = searchMode === "Query"
    ? insights
    : insights.filter((insight) =>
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
        <NewInsightDialog
          isOpen={isDialogOpen}
          onOpenChange={setIsDialogOpen}
          newInsightText={newInsightText}
          setNewInsightText={setNewInsightText}
        />
      </div>
      <ButtonGroup className="w-full">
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
        <Button
          type="button"
          variant="outline"
          className="w-20 bg-card"
          onClick={() =>
            setSearchMode(searchMode === "Filter" ? "Query" : "Filter")}
        >
          {searchMode}
        </Button>
      </ButtonGroup>

      {isLoading
        ? <Skeleton className="grid gap-4 md:grid-cols-2 lg:grid-cols-3" />
        : (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {filteredInsights.map((insight, index) => (
              <Card key={index} className="flex flex-col">
                <CardContent>
                  <p className="whitespace-pre-wrap">{insight.content}</p>
                </CardContent>
                <CardFooter className="text-muted-foreground justify-between">
                  <span>{formatDate(insight.createdAt)}</span>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="text-destructive hover:text-destructive/90"
                    disabled={deleteMut.isPending}
                    onClick={(e) => {
                      e.stopPropagation();
                      deleteMut.mutate(insight.id);
                    }}
                  >
                    {deleteMut.isPending ? <Spinner /> : <Trash2 />}
                  </Button>
                </CardFooter>
              </Card>
            ))}
            {searchMode === "Filter"
              ? filteredInsights.length === 0 && (
                <div className="col-span-full text-center text-muted-foreground py-8">
                  No insights found.
                </div>
              )
              // TODO: Handle no insights for query case
              : filteredInsights.length === 0 && (
                <div className="col-span-full text-center text-muted-foreground py-8">
                  Press enter to query insights.
                </div>
              )}
          </div>
        )}
    </div>
  );
}
