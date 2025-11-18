import { useLoaderData } from "react-router";
import { columns, DataTable } from "@/components/rules/RulesTable.tsx";

export default function RulesPage() {
  const { rules } = useLoaderData();
  console.log("got rules", rules);

  return <DataTable columns={columns} data={rules} />;
}
