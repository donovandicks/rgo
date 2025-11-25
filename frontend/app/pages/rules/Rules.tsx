import { useQuery } from "@tanstack/react-query";

import { Link } from "react-router";
import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { columns, DataTable } from "@/components/rules/RulesTable.tsx";
import { listRules } from "@/lib/rules/list-rules.ts";
import { Separator } from "@/components/ui/separator.tsx";

/** Page for displaying a list of rules. */
export default function RulesPage() {
  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ["rules"],
    queryFn: listRules,
  });

  if (isLoading) {
    return <div>Loading...</div>;
  }

  if (isError) {
    return <div>Error fetching rules</div>;
  }

  return (
    <div className="container mx-auto py-8 w-full">
      <div className="flex items-center justify-between mb-1">
        <div className="mt-1">
          <h2 className="text-3xl font-bold tracking-tight">Rules</h2>
          <p className="text-muted-foreground">
            Manage and configure your business rules.
          </p>
        </div>
        <Link to="/rules/new">
          <Button type="button">
            <Plus /> New
          </Button>
        </Link>
      </div>
      <Separator className="mb-6" />
      <DataTable
        columns={columns}
        data={data?.rules ?? []}
        onRefresh={() => refetch()}
      />
    </div>
  );
}
