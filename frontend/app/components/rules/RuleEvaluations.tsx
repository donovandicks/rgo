import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card.tsx";

export function RuleEvaluations() {
  return (
    <div className="space-y-4">
      <Card>
        <CardHeader>
          <CardTitle>Recent Evaluations</CardTitle>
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
  );
}
