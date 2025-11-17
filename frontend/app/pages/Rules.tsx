import { useLoaderData } from "react-router";

export default function RulesPage() {
  const { rules } = useLoaderData();
  console.log("got rules", rules);

  return <></>;
}
