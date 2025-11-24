import { useQuery } from "@tanstack/react-query";

import { columns, DataTable } from "@/components/rules/RulesTable.tsx";
import { listRules } from "@/lib/rules/list-rules.ts";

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
    <div className="hidden h-full flex-1 flex-col space-y-8 p-8 md:flex">
      <div className="flex items-center justify-between space-y-2">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Rules</h2>
          <p className="text-muted-foreground">
            Manage and configure your business rules.
          </p>
        </div>
      </div>
      <DataTable
        columns={columns}
        data={data?.rules ?? []}
        onRefresh={() => refetch()}
      />
    </div>
  );
}
