import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card.tsx";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table.tsx";
import { Skeleton } from "@/components/ui/skeleton.tsx";
import { Button } from "@/components/ui/button.tsx";
import {
  Activity,
  AlertTriangle,
  CheckCircle,
  Clock,
  RefreshCcw,
} from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { getRuleStats } from "@/lib/rules/get-stats.ts";
import { cn } from "@/lib/utils.ts";
import { useState } from "react";

const formatLatency = (micros: number) => {
  if (micros < 1000) return `${micros.toFixed(0)}µs`;
  return `${(micros / 1000).toFixed(2)}ms`;
};

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleString();
};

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

  // Calculate summary statistics
  const totalExecutions =
    data?.reduce((acc, curr) => acc + curr.execCount, 0) || 0;
  const totalPass = data?.reduce((acc, curr) => acc + curr.passCount, 0) || 0;
  const totalFail = data?.reduce((acc, curr) => acc + curr.failCount, 0) || 0;
  const weightedLatencySum = data?.reduce(
    (acc, curr) => acc + (curr.averageLatency * curr.execCount),
    0,
  ) || 0;
  const overallAvgLatency = totalExecutions > 0
    ? weightedLatencySum / totalExecutions
    : 0;
  const passRate = totalExecutions > 0
    ? (totalPass / totalExecutions) * 100
    : 0;

  return (
    isLoading ? <Skeleton className="h-32" /> : (
      <div className="space-y-6">
        {/* Summary Cards */}
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">
                Total Executions
              </CardTitle>
              <Activity className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{totalExecutions}</div>
            </CardContent>
          </Card>
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">Pass Rate</CardTitle>
              <CheckCircle className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{passRate.toFixed(1)}%</div>
              <p className="text-xs text-muted-foreground">
                {totalPass} passed
              </p>
            </CardContent>
          </Card>
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">Failures</CardTitle>
              <AlertTriangle className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{totalFail}</div>
              <p className="text-xs text-muted-foreground">
                {totalExecutions > 0
                  ? ((totalFail / totalExecutions) * 100).toFixed(1)
                  : 0}% failure rate
              </p>
            </CardContent>
          </Card>
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">Avg Latency</CardTitle>
              <Clock className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">
                {formatLatency(overallAvgLatency)}
              </div>
            </CardContent>
          </Card>
        </div>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle>Recent Evaluations</CardTitle>
            <Button
              variant="outline"
              size="sm"
              type="button"
              disabled={isLoading || isRefreshing}
              onClick={async () => {
                setIsRefreshing(true);
                await refetch();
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
            {isError
              ? (
                <div className="text-red-500">
                  Failed to load evaluation statistics.
                </div>
              )
              : !data || data.length === 0
              ? (
                <div className="flex flex-col items-center justify-center py-8 text-center">
                  <Activity className="h-12 w-12 text-muted-foreground/50 mb-4" />
                  <p className="text-lg font-medium text-muted-foreground">
                    No evaluation history available
                  </p>
                  <p className="text-sm text-muted-foreground/80">
                    Run some tests to see statistics here.
                  </p>
                </div>
              )
              : (
                <div className="rounded-md border">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Window Start</TableHead>
                        <TableHead className="text-right">Executions</TableHead>
                        <TableHead className="text-right">Pass</TableHead>
                        <TableHead className="text-right">Fail</TableHead>
                        <TableHead className="text-right">Pass Rate</TableHead>
                        <TableHead className="text-right">
                          Avg Latency
                        </TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {data.map((stat, index) => (
                        <TableRow key={index}>
                          <TableCell className="font-medium">
                            {formatDate(stat.windowStart)}
                          </TableCell>
                          <TableCell className="text-right font-mono">
                            {stat.execCount}
                          </TableCell>
                          <TableCell className="text-right font-mono text-green-600">
                            {stat.passCount}
                          </TableCell>
                          <TableCell className="text-right font-mono text-red-600">
                            {stat.failCount}
                          </TableCell>
                          <TableCell className="text-right font-mono">
                            {stat.execCount > 0
                              ? `${
                                ((stat.passCount / stat.execCount) * 100)
                                  .toFixed(1)
                              }%`
                              : "N/A"}
                          </TableCell>
                          <TableCell className="text-right font-mono">
                            {formatLatency(stat.averageLatency)}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              )}
          </CardContent>
        </Card>
      </div>
    )
  );
}
