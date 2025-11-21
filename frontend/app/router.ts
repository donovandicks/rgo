import ChatPage from "@/pages/Chat.tsx";
import RulePage from "@/pages/rules/Rule.tsx";
import RulesPage from "@/pages/rules/Rules.tsx";
import { createBrowserRouter } from "react-router";
import { getRule } from "@/lib/rules/get-rule.ts";

export const router = createBrowserRouter([
  {
    path: "/chat",
    Component: ChatPage,
  },
  {
    path: "/rules",
    Component: RulesPage,
  },
  {
    path: "/rules/new",
    Component: RulePage,
  },
  {
    path: "/rules/:ruleId",
    loader: async ({ params }) => {
      const rule = await getRule(params.ruleId!);
      return { rule };
    },
    Component: RulePage,
  },
]);
