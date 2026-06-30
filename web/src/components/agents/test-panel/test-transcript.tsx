"use client";

import { useEffect, useRef } from "react";
import { User, Bot, Wrench } from "lucide-react";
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
        Start speaking to begin the conversation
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
          ) : (
            <div
              className={cn(
                "rounded-lg px-3 py-1.5 text-xs max-w-[85%]",
                entry.role === "user"
                  ? "bg-primary text-primary-foreground"
                  : "bg-muted",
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
