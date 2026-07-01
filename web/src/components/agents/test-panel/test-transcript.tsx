"use client";

import { useEffect, useRef } from "react";
import { User, Bot, Wrench } from "lucide-react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { cn } from "@/lib/utils";

interface TranscriptEntry {
  role: "user" | "agent" | "system";
  text: string;
  isPartial?: boolean;
}

interface TestTranscriptProps {
  transcript: TranscriptEntry[];
}

export function TestTranscript({ transcript }: TestTranscriptProps) {
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [transcript]);

  if (transcript.length === 0) {
    return (
      <div className="flex-1 flex items-center justify-center text-sm text-muted-foreground">
        Start a conversation to begin
      </div>
    );
  }

  return (
    <div className="flex-1 overflow-y-auto space-y-2 p-3">
      {transcript.map((entry, i) => (
        <div
          key={i}
          className={cn(
            "flex gap-2",
            entry.role === "user" && "justify-end",
            entry.role === "system" && "justify-center"
          )}
        >
          {entry.role === "agent" && (
            <Bot className="h-4 w-4 mt-1 shrink-0 text-purple-500" />
          )}
          {entry.role === "system" ? (
            <span className="text-[10px] text-muted-foreground flex items-center gap-1">
              <Wrench className="h-3 w-3" />
              {entry.text}
            </span>
          ) : entry.role === "agent" ? (
            <div
              className={cn(
                "rounded-lg px-3 py-1.5 text-xs max-w-[85%] bg-muted overflow-x-auto",
                entry.isPartial && "opacity-60 italic"
              )}
            >
              <ReactMarkdown
                remarkPlugins={[remarkGfm]}
                components={{
                  table: ({ children }) => (
                    <table className="w-full text-[10px] border-collapse my-1">
                      {children}
                    </table>
                  ),
                  thead: ({ children }) => (
                    <thead className="border-b border-border">{children}</thead>
                  ),
                  th: ({ children }) => (
                    <th className="text-left px-1.5 py-0.5 font-semibold">{children}</th>
                  ),
                  td: ({ children }) => (
                    <td className="px-1.5 py-0.5 border-t border-border/50">{children}</td>
                  ),
                  p: ({ children }) => <p className="mb-1 last:mb-0">{children}</p>,
                  ul: ({ children }) => <ul className="list-disc pl-3 mb-1">{children}</ul>,
                  ol: ({ children }) => <ol className="list-decimal pl-3 mb-1">{children}</ol>,
                  li: ({ children }) => <li className="mb-0.5">{children}</li>,
                  strong: ({ children }) => <strong className="font-semibold">{children}</strong>,
                  code: ({ children }) => (
                    <code className="bg-background/50 px-0.5 rounded text-[10px]">{children}</code>
                  ),
                }}
              >
                {entry.text}
              </ReactMarkdown>
            </div>
          ) : (
            <div
              className={cn(
                "rounded-lg px-3 py-1.5 text-xs max-w-[85%] bg-primary text-primary-foreground",
                entry.isPartial && "opacity-60 italic"
              )}
            >
              {entry.text}
            </div>
          )}
          {entry.role === "user" && (
            <User className="h-4 w-4 mt-1 shrink-0 text-blue-500" />
          )}
        </div>
      ))}
      <div ref={bottomRef} />
    </div>
  );
}
