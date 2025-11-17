import { useState } from "react";
import { ChatWindow } from "@/components/chat/ChatWindow";
import { MessageInput } from "@/components/chat/MessageInput";
import type { MessageProps } from "@/components/chat/Message";

export default function ChatPage() {
  const [messages, setMessages] = useState<MessageProps[]>([
    { text: "Hello! How can I help you today?", sender: "system" },
  ]);
  const [inputValue, setInputValue] = useState("");

  const handleSendMessage = () => {
    if (inputValue.trim()) {
      const newMessage: MessageProps = {
        text: inputValue,
        sender: "user",
      };
      setMessages((prevMessages) => [...prevMessages, newMessage]);
      setInputValue("");

      // Simulate system response
      setTimeout(() => {
        const systemMessage: MessageProps = {
          text: "This is a simulated response.",
          sender: "system",
        };
        setMessages((prevMessages) => [...prevMessages, systemMessage]);
      }, 1000);
    }
  };

  return (
    <div className="flex flex-col h-screen">
      <ChatWindow messages={messages} />
      <MessageInput
        inputValue={inputValue}
        onInputValueChange={setInputValue}
        onSendMessage={handleSendMessage}
      />
    </div>
  );
}
