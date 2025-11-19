import type { Edges, Node } from "../../lib/rules/types.ts";
import { NodeForm } from "./NodeForm.tsx";
import { Button } from "../ui/button.tsx";
import { Plus } from "lucide-react";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "../ui/select.tsx";
import { Label } from "../ui/label.tsx";

interface EdgesFormProps {
  edges: Edges;
  onChange: (edges: Edges) => void;
}

export function EdgesForm({ edges, onChange }: EdgesFormProps) {
  const handleAddNode = () => {
    const newNode: Node = {
      condition: {
        attribute: "",
        operation: "equals",
        testValue: "",
      },
    };
    onChange({
      ...edges,
      nodes: [...edges.nodes, newNode],
    });
  };

  const handleUpdateNode = (index: number, updatedNode: Node) => {
    const newNodes = [...edges.nodes];
    newNodes[index] = updatedNode;
    onChange({ ...edges, nodes: newNodes });
  };

  const handleRemoveNode = (index: number) => {
    const newNodes = edges.nodes.filter((_, i) => i !== index);
    onChange({ ...edges, nodes: newNodes });
  };

  return (
    <div className="grid gap-4">
      <div className="flex items-center gap-4">
        <div className="grid gap-2 w-[150px]">
          <Label>Logic</Label>
          <Select
            value={edges.kind}
            onValueChange={(value: "and" | "or") =>
              onChange({ ...edges, kind: value })}
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="and">AND</SelectItem>
              <SelectItem value="or">OR</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <Button
          variant="outline"
          size="sm"
          onClick={handleAddNode}
          className="mt-6"
        >
          <Plus className="mr-2 h-4 w-4" /> Add Node
        </Button>
      </div>

      <div className="grid gap-4 pl-4 border-l-2 border-dashed">
        {edges.nodes.map((node, index) => (
          <NodeForm
            key={index}
            node={node}
            onChange={(updatedNode) => handleUpdateNode(index, updatedNode)}
            onRemove={() => handleRemoveNode(index)}
          />
        ))}
      </div>
    </div>
  );
}
