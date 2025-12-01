import { Trash2 } from "lucide-react";
import { formatDate } from "@/lib/utils.ts";
import { Card, CardContent, CardFooter } from "@/components/ui/card";
import { Button } from "@/components/ui/button.tsx";
import { Spinner } from "@/components/ui/spinner.tsx";
import type { Insight } from "../../lib/insights/types.ts";
import type { UseMutationResult } from "@tanstack/react-query";
import { Badge } from "../ui/badge.tsx";

export interface InsightCardProps {
  insight: Insight;
  onDelete?: UseMutationResult<boolean, Error, string, unknown>;
}

const formatter = new Intl.NumberFormat("en-US", {
  style: "percent",
  minimumFractionDigits: 0,
  maximumFractionDigits: 0,
});

export function InsightCard({ insight, onDelete }: InsightCardProps) {
  return (
    <Card className="flex flex-col">
      <CardContent className="flex justify-between">
        <p className="whitespace-pre-wrap">{insight.content}</p>
        {insight.similarity
          ? (
            <Badge variant="secondary">
              {formatter.format(insight.similarity)}
            </Badge>
          )
          : undefined}
      </CardContent>
      <CardFooter className="text-muted-foreground justify-between">
        <span>{formatDate(insight.createdAt)}</span>
        {!onDelete ? undefined : (
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="text-destructive hover:text-destructive/90"
            disabled={onDelete.isPending}
            onClick={(e) => {
              e.stopPropagation();
              onDelete.mutate(insight.id);
            }}
          >
            {onDelete.isPending ? <Spinner /> : <Trash2 />}
          </Button>
        )}
      </CardFooter>
    </Card>
  );
}
