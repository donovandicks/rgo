import { useState } from "react";
import { Search } from "lucide-react";
import { Button } from "@/components/ui/button.tsx";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog.tsx";
import { ScrollArea } from "@/components/ui/scroll-area.tsx";
import { Textarea } from "@/components/ui/textarea.tsx";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { listInsights } from "../../lib/insights/list-insights.ts";
import { Spinner } from "../ui/spinner.tsx";
import { InsightCard } from "./InsightCard.tsx";

export function QueryInsightDialog() {
  const [query, setQuery] = useState<string>("");

  const queryClient = useQueryClient();
  const { data: insights = [], isLoading, refetch } = useQuery({
    staleTime: 1 * 60 * 60 * 1000,
    enabled: false,
    queryKey: ["insights", query],
    queryFn: () => listInsights(query),
  });

  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button variant="outline" className="bg-card">
          <Search className="h-4 w-4" /> Query
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Query for Insights</DialogTitle>
        </DialogHeader>
        <div className="py-4">
          <Textarea
            placeholder="Enter your question here..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            className="min-h-[50px]"
          />
        </div>
        <ScrollArea className="rounded-md">
          {insights.map((i, index) => <InsightCard key={index} insight={i} />)}
        </ScrollArea>
        <DialogFooter>
          <DialogClose asChild>
            <Button type="button" variant="outline">Close</Button>
          </DialogClose>
          <Button
            type="button"
            disabled={isLoading}
            onClick={() => {
              queryClient.invalidateQueries({ queryKey: ["insights", query] });
              refetch();
            }}
          >
            {isLoading ? <Spinner /> : undefined}
            Search
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
