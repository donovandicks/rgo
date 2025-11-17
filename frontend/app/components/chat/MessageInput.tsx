import React from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

type MessageInputProps = {
  inputValue: string;
  onInputValueChange: (value: string) => void;
  onSendMessage: () => void;
};

export function MessageInput({
  inputValue,
  onInputValueChange,
  onSendMessage,
}: MessageInputProps) {
  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    onInputValueChange(e.target.value);
  };

  const handleSendMessage = () => {
    if (inputValue.trim()) {
      onSendMessage();
    }
  };

  const handleKeyPress = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter") {
      handleSendMessage();
    }
  };

  return (
    <div className="flex w-full items-center space-x-2 p-4 border-t">
      <Input
        type="text"
        placeholder="Type your message..."
        value={inputValue}
        onChange={handleInputChange}
        onKeyPress={handleKeyPress}
        className="flex-1"
      />
      <Button type="submit" onClick={handleSendMessage}>
        Send
      </Button>
    </div>
  );
}
