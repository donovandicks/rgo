import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card.tsx";
import { Skeleton } from "@/components/ui/skeleton.tsx";
import { Button } from "@/components/ui/button.tsx";
import { RefreshCcw } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { getRuleStats } from "@/lib/rules/get-stats.ts";
import { delay } from "@std/async";
import { cn } from "../../lib/utils.ts";
import { useState } from "react";

export interface RuleEvaluationsProps {
  ruleId: string;
}

export function RuleEvaluations({ ruleId }: RuleEvaluationsProps) {
  const [isRefreshing, setIsRefreshing] = useState<boolean>(false);
  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: [`${ruleId}-stats`],
    queryFn: () => getRuleStats(ruleId),
    refetchInterval: 60000,
  });

  return (
    isLoading ? <Skeleton className="h-32" /> : (
      <div className="space-y-4">
        <Card>
          <CardHeader className="flex justify-between">
            <CardTitle>Recent Evaluations</CardTitle>
            <Button
              variant="outline"
              size="sm"
              type="button"
              disabled={isLoading || isRefreshing}
              onClick={() => {
                setIsRefreshing(true);
                refetch();
                setIsRefreshing(false);
              }}
            >
              <RefreshCcw
                className={cn(
                  "mr-2 h-4 w-4",
                  isRefreshing && "animate-spin direction-reverse",
                )}
              />{" "}
              Refresh
            </Button>
          </CardHeader>
          <CardContent>
            <p className="text-muted-foreground">
              Evaluation history will appear here.
            </p>
            {/* Placeholder for future list/table */}
            <div className="mt-4 h-32 border-2 border-dashed rounded-lg flex items-center justify-center text-sm text-muted-foreground bg-muted/50">
              Evaluation History Skeleton
            </div>
          </CardContent>
        </Card>
      </div>
    )
  );
}
