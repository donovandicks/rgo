import * as React from "react";
import { X } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";

interface TagInputProps
  extends
    Omit<React.InputHTMLAttributes<HTMLInputElement>, "value" | "onChange"> {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  className?: string;
}

export function TagInput({
  value,
  onChange,
  placeholder,
  className,
  ...props
}: TagInputProps) {
  const [inputValue, setInputValue] = React.useState("");

  // Split the comma-separated value into an array of tags
  const tags = React.useMemo(() => {
    return value ? value.split(",").map((v) => v.trim()).filter(Boolean) : [];
  }, [value]);

  const addTag = (tag: string) => {
    const trimmedTag = tag.trim();
    if (trimmedTag && !tags.includes(trimmedTag)) {
      const newTags = [...tags, trimmedTag];
      onChange(newTags.join(", "));
      setInputValue("");
    }
  };

  const removeTag = (tagToRemove: string) => {
    const newTags = tags.filter((tag) => tag !== tagToRemove);
    onChange(newTags.join(", "));
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter" || e.key === ",") {
      e.preventDefault();
      addTag(inputValue);
    } else if (e.key === "Backspace" && !inputValue && tags.length > 0) {
      removeTag(tags[tags.length - 1]);
    }
  };

  const handleBlur = () => {
    if (inputValue) {
      addTag(inputValue);
    }
  };

  const handleTagClick = (tag: string) => {
    removeTag(tag);
    setInputValue(tag);
    // Focus the input after a short delay to ensure the UI has updated
    setTimeout(() => {
      const input = document.getElementById("tag-input-field");
      if (input) {
        input.focus();
      }
    }, 0);
  };

  return (
    <div
      className={cn(
        "flex min-h-[40px] w-full flex-wrap gap-2 rounded-md border border-input px-3 py-2 text-sm ring-offset-background focus-within:ring-2 focus-within:ring-ring focus-within:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50",
        className,
      )}
    >
      {tags.map((tag) => (
        <Badge
          key={tag}
          variant="secondary"
          className="cursor-pointer hover:bg-secondary/80"
          onClick={() => handleTagClick(tag)}
        >
          {tag}
          <button
            type="button"
            className="ml-1 ring-offset-background rounded-full outline-none"
            onClick={(e) => {
              e.stopPropagation();
              removeTag(tag);
            }}
          >
            <X className="h-3 w-3 text-muted-foreground hover:text-foreground" />
            <span className="sr-only">Remove {tag}</span>
          </button>
        </Badge>
      ))}
      <input
        id="tag-input-field"
        type="text"
        className="flex-1 bg-transparent outline-none placeholder:text-muted-foreground min-w-[120px]"
        placeholder={tags.length === 0 ? placeholder : ""}
        value={inputValue}
        onChange={(e) => setInputValue(e.target.value)}
        onKeyDown={handleKeyDown}
        onBlur={handleBlur}
        {...props}
      />
    </div>
  );
}
