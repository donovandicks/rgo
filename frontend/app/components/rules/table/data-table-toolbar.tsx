"use client";

import * as React from "react";
import { Link } from "react-router";
import type { Table } from "@tanstack/react-table";
import { Plus, X } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { DataTableViewOptions } from "./data-table-view-options.tsx";

interface DataTableToolbarProps<TData> {
  table: Table<TData>;
  onRefresh?: () => void;
}

export function DataTableToolbar<TData>({
  table,
  onRefresh,
}: DataTableToolbarProps<TData>) {
  const isFiltered = table.getState().columnFilters.length > 0;
  const nameColumn = table.getColumn("name");
  const nameFilterValue =
    (nameColumn?.getFilterValue() as string | undefined) ?? "";

  const handleFilterChange = React.useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      nameColumn?.setFilterValue(event.target.value);
    },
    [nameColumn],
  );

  const handleResetFilters = React.useCallback(() => {
    table.resetColumnFilters();
  }, [table]);

  return (
    <div className="flex items-center justify-between">
      <div className="flex flex-1 items-center space-x-2">
        <Input
          placeholder="Filter rules..."
          value={nameFilterValue}
          onChange={handleFilterChange}
          disabled={!nameColumn}
          className="h-9 w-[150px] lg:w-[250px]"
        />
        {isFiltered && (
          <Button
            variant="ghost"
            onClick={handleResetFilters}
            className="h-8 px-2 lg:px-3"
          >
            Reset
            <X className="ml-2 h-4 w-4" />
          </Button>
        )}
        <Link to="/rules/new">
          <Button variant="outline" size="sm">
            <Plus /> New
          </Button>
        </Link>
      </div>
      <div className="flex items-center space-x-2">
        {onRefresh && (
          <Button variant="outline" size="sm" onClick={onRefresh}>
            Refresh
          </Button>
        )}
        <DataTableViewOptions table={table} />
      </div>
    </div>
  );
}
