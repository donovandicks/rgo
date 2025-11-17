import { Message, type MessageProps } from "./Message";

type ChatWindowProps = {
  messages: MessageProps[];
};

export function ChatWindow({ messages }: ChatWindowProps) {
  return (
    <div className="flex-1 p-4 space-y-4 overflow-y-auto">
      {messages.map((message, index) => <Message key={index} {...message} />)}
    </div>
  );
}
