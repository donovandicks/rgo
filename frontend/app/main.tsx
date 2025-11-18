import "./index.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { createBrowserRouter } from "react-router";
import { RouterProvider } from "react-router/dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import ChatPage from "@/pages/Chat.tsx";
import RulesPage from "@/pages/Rules.tsx";
import { Toaster } from "@/components/ui/sonner.tsx";

const queryClient = new QueryClient();

const router = createBrowserRouter([
  {
    path: "/chat",
    Component: ChatPage,
  },
  {
    path: "/rules",
    Component: RulesPage,
  },
]);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
      <Toaster position="top-center" />
    </QueryClientProvider>
  </StrictMode>,
);
