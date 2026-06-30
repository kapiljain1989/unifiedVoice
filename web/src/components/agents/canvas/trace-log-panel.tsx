"use client";

import { useEffect, useRef } from "react";
import { Activity, X, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Badge } from "@/components/ui/badge";
import { useAgentCanvasStore } from "@/stores/agent-canvas-store";

interface TraceLogPanelProps {
  onClose: () => void;
}

const eventColors: Record<string, string> = {
  enter: "bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200",
  exit: "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200",
  error: "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200",
  skip: "bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200",
};

export function TraceLogPanel({ onClose }: TraceLogPanelProps) {
  const traceLog = useAgentCanvasStore((s) => s.traceLog);
  const clearTrace = useAgentCanvasStore((s) => s.clearTrace);
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [traceLog.length]);

  const formatTime = (ts: number) => {
    const d = new Date(ts);
    return d.toLocaleTimeString(undefined, {
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
    });
  };

  return (
    <div className="w-72 border-l bg-background flex flex-col">
      <div className="flex items-center justify-between border-b px-3 py-2">
        <div className="flex items-center gap-1.5">
          <Activity className="h-3.5 w-3.5 text-muted-foreground" />
          <span className="text-xs font-medium">Execution Trace</span>
          {traceLog.length > 0 && (
            <Badge variant="secondary" className="text-[9px] px-1 py-0">
              {traceLog.length}
            </Badge>
          )}
        </div>
        <div className="flex items-center gap-0.5">
          {traceLog.length > 0 && (
            <Button variant="ghost" size="icon-xs" onClick={clearTrace}>
              <Trash2 className="h-3 w-3" />
            </Button>
          )}
          <Button variant="ghost" size="icon-xs" onClick={onClose}>
            <X className="h-3.5 w-3.5" />
          </Button>
        </div>
      </div>
      <ScrollArea className="flex-1" ref={scrollRef}>
        {traceLog.length === 0 ? (
          <div className="px-3 py-8 text-center text-xs text-muted-foreground">
            No trace events yet. Start a test session to see execution flow.
          </div>
        ) : (
          <div className="p-2 space-y-0.5">
            {traceLog.map((entry, idx) => (
              <div
                key={idx}
                className="flex items-start gap-1.5 rounded px-2 py-1 text-[10px] hover:bg-muted/50"
              >
                <span className="text-muted-foreground shrink-0 font-mono">
                  {formatTime(entry.timestamp)}
                </span>
                <Badge
                  className={`text-[9px] px-1 py-0 shrink-0 ${eventColors[entry.event] ?? eventColors.skip}`}
                >
                  {entry.event}
                </Badge>
                <span className="truncate font-medium">{entry.nodeType}</span>
                {entry.durationMs !== undefined && (
                  <span className="text-muted-foreground shrink-0 ml-auto">
                    {entry.durationMs}ms
                  </span>
                )}
              </div>
            ))}
          </div>
        )}
      </ScrollArea>
    </div>
  );
}
