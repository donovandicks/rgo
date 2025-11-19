import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "../ui/dialog.tsx";
import { Button } from "../ui/button.tsx";
import { Plus } from "lucide-react";
import { Input } from "../ui/input.tsx";

export default function NewRuleDialog() {
  return (
    <Dialog>
      <form>
        <DialogTrigger asChild>
          <Button variant="outline">
            <Plus />New
          </Button>
        </DialogTrigger>
        <DialogContent className="sm:max-w-[425px]">
          <DialogHeader>
            <DialogTitle>Create rule</DialogTitle>
          </DialogHeader>
          <div className="grid gap-4">
            <Input type="text" placeholder="Name" />
          </div>
        </DialogContent>
      </form>
    </Dialog>
  );
}
