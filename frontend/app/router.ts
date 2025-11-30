import RulePage from "@/pages/rules/Rule.tsx";
import RulesPage from "@/pages/rules/Rules.tsx";
import Layout from "@/pages/layout.tsx";
import NotFound from "./pages/NotFound.tsx";
import { getRule } from "@/lib/rules/get-rule.ts";
import { createBrowserRouter } from "react-router";
import Insights from "./pages/insights/Insights.tsx";

export const router = createBrowserRouter([
  {
    id: "mainLayout",
    Component: Layout,
    ErrorBoundary: NotFound,
    children: [
      {
        id: "rules",
        path: "/rules",
        Component: RulesPage,
      },
      {
        id: "new-rule",
        path: "/rules/new",
        Component: RulePage,
      },
      {
        id: "existing-rule",
        path: "/rules/:ruleId",
        loader: async ({ params }) => {
          const rule = await getRule(params.ruleId!);
          return { rule };
        },
        Component: RulePage,
      },
      {
        id: "insights",
        path: "/insights",
        Component: Insights,
      },
    ],
  },
]);
