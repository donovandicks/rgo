import "./index.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { createBrowserRouter } from "react-router";
import { RouterProvider } from "react-router/dom";
import ChatPage from "@/pages/Chat.tsx";
import RulesPage from "@/pages/Rules.tsx";
import { listRules } from "./lib/get-rules.ts";

const router = createBrowserRouter([
  {
    path: "/chat",
    Component: ChatPage,
  },
  {
    path: "/rules",
    loader: listRules,
    Component: RulesPage,
  },
]);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>,
);
