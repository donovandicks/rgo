"use client";

import type { Column } from "@tanstack/react-table";
import { ArrowDown, ArrowUp, ChevronsUpDown } from "lucide-react";

import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

interface DataTableColumnHeaderProps<TData, TValue>
  extends React.HTMLAttributes<HTMLDivElement> {
  column: Column<TData, TValue>;
  title: string;
}

const sortIcons = {
  "asc": <ArrowUp className="ml-2 h-4 w-4" />,
  "desc": <ArrowDown className="ml-2 h-4 w-4" />,
  "false": <ChevronsUpDown className="ml-2 h-4 w-4" />,
};

export function DataTableColumnHeader<TData, TValue>({
  column,
  title,
  className,
}: DataTableColumnHeaderProps<TData, TValue>) {
  if (!column.getCanSort()) {
    return <div className={cn(className)}>{title}</div>;
  }

  const sortHandler = () => {
    switch (column.getIsSorted()) {
      case false:
        // Convert to asc
        column.toggleSorting(false);
        break;
      case "asc":
        // Convert to desc
        column.toggleSorting(true);
        break;
      case "desc":
        column.clearSorting();
        break;
    }
  };

  return (
    <div className={cn("flex items-center space-x-2", className)}>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            variant="ghost"
            size="sm"
            className="-ml-3 h-8 data-[state=open]:bg-accent"
            onClick={sortHandler}
          >
            <span>{title}</span>
            {sortIcons[`${column.getIsSorted()}`]}
          </Button>
        </DropdownMenuTrigger>
      </DropdownMenu>
    </div>
  );
}
