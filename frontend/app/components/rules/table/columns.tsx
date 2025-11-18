"use client";

import { createColumnHelper } from "@tanstack/react-table";
import type { Rule } from "@/lib/types.ts";

const columnHelper = createColumnHelper<Rule>();

export const columns = [
  columnHelper.accessor("id", { header: "ID" }),
  columnHelper.accessor("hash", { header: "Hash" }),
  columnHelper.accessor("name", { header: "Name" }),
  columnHelper.accessor("active", { header: "Active" }),
];
