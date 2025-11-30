import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Search } from "lucide-react";

import { listInsights } from "@/lib/insights/list-insights";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardFooter } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton.tsx";
import { formatDate } from "@/lib/utils.ts";
import { NewInsightDialog } from "../../components/insights/NewInsightDialog.tsx";

export default function Insights() {
  const [searchQuery, setSearchQuery] = useState("");
  const [isNewInsightDialogOpen, setIsNewInsightDialogOpen] = useState(false);
  const [newInsightText, setNewInsightText] = useState("");

  const { data: insights = [], isLoading } = useQuery({
    queryKey: ["insights"],
    queryFn: listInsights,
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
        <NewInsightDialog
          isOpen={isNewInsightDialogOpen}
          onOpenChange={setIsNewInsightDialogOpen}
          newInsightText={newInsightText}
          setNewInsightText={setNewInsightText}
        />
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
