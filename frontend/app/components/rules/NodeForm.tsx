import type { Edges, Node } from "@/lib/rules/types.ts";
import { ConditionForm } from "./ConditionForm.tsx";
import { EdgesForm } from "./EdgesForm.tsx";
import { Button } from "@/components/ui/button.tsx";
import { Plus, Trash2 } from "lucide-react";

interface NodeFormProps {
  node: Node;
  onChange: (node: Node) => void;
  onRemove?: () => void;
  isRoot?: boolean;
}

export function NodeForm(
  { node, onChange, onRemove, isRoot = false }: NodeFormProps,
) {
  const handleAddEdges = () => {
    const newEdges: Edges = {
      kind: "and",
      nodes: [],
    };
    onChange({ ...node, edges: newEdges });
  };

  const handleRemoveEdges = () => {
    const { edges: _edges, ...rest } = node;
    onChange(rest);
  };

  return (
    <div className="flex flex-col gap-2 p-4 border rounded-md bg-card text-card-foreground shadow-sm">
      <div className="flex justify-between items-start">
        <h4 className="text-sm font-medium leading-none">Node</h4>
        {!isRoot && onRemove && (
          <Button variant="ghost" size="icon" type="button" onClick={onRemove}>
            <Trash2 className="h-4 w-4 text-destructive" />
          </Button>
        )}
      </div>

      <ConditionForm
        condition={node.condition}
        onChange={(newCondition) =>
          onChange({ ...node, condition: newCondition })}
      />

      {node.edges
        ? (
          <div className="pl-6 border-l-2 border-muted">
            <div className="flex justify-between items-center mb-2">
              <span className="text-sm text-muted-foreground">Edges</span>
              <Button
                variant="ghost"
                size="sm"
                type="button"
                onClick={handleRemoveEdges}
              >
                Remove Edges
              </Button>
            </div>
            <EdgesForm
              edges={node.edges}
              onChange={(newEdges: Edges) =>
                onChange({ ...node, edges: newEdges })}
            />
          </div>
        )
        : (
          <Button
            variant="outline"
            size="sm"
            type="button"
            onClick={handleAddEdges}
            className="w-fit"
          >
            <Plus className="mr-2 h-4 w-4" /> Add Edges
          </Button>
        )}
    </div>
  );
}
