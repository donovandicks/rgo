import { cn } from "@/lib/utils";

export type MessageProps = {
  text: string;
  sender: "user" | "system";
};

export function Message({ text, sender }: MessageProps) {
  const messageClass = cn(
    "p-3 rounded-lg max-w-xs",
    {
      "bg-blue-500 text-white": sender === "user",
      "bg-gray-200 text-gray-900": sender === "system",
    },
  );

  return (
    <div
      className={cn("flex", {
        "justify-end": sender === "user",
        "justify-start": sender === "system",
      })}
    >
      <div className={messageClass}>
        <p className="text-sm">{text}</p>
      </div>
    </div>
  );
}
