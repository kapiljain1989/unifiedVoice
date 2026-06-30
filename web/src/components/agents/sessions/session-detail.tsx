"use client";

import { Clock, User, Bot, Wrench } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { useSessionTurns } from "@/hooks/use-agent-sessions";
import type { SessionTurn } from "@/lib/api/types";

interface SessionDetailProps {
  sessionId: string;
}

export function SessionDetail({ sessionId }: SessionDetailProps) {
  const { data: turns, isLoading } = useSessionTurns(sessionId);

  if (isLoading) {
    return (
      <div className="space-y-3 p-4">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton key={i} className="h-16 w-full" />
        ))}
      </div>
    );
  }

  if (!turns?.length) {
    return (
      <p className="py-4 text-center text-sm text-muted-foreground">
        No turns recorded.
      </p>
    );
  }

  return (
    <div className="space-y-2 p-4">
      {turns.map((turn) => (
        <TurnEntry key={turn.turn_id} turn={turn} />
      ))}
    </div>
  );
}

function TurnEntry({ turn }: { turn: SessionTurn }) {
  return (
    <div className="rounded-lg border p-3 space-y-2">
      <div className="flex items-center justify-between">
        <span className="text-xs font-medium text-muted-foreground">
          Turn {turn.turn_number}
        </span>
        <div className="flex items-center gap-2 text-[10px] text-muted-foreground">
          {turn.total_latency_ms != null && (
            <span className="flex items-center gap-0.5">
              <Clock className="h-3 w-3" />
              {turn.total_latency_ms}ms
            </span>
          )}
          {turn.was_interrupted && (
            <Badge variant="outline" className="text-[10px]">
              Interrupted
            </Badge>
          )}
        </div>
      </div>

      {turn.user_text && (
        <div className="flex gap-2">
          <User className="h-3.5 w-3.5 mt-0.5 shrink-0 text-blue-500" />
          <p className="text-xs">{turn.user_text}</p>
        </div>
      )}

      {turn.agent_text && (
        <div className="flex gap-2">
          <Bot className="h-3.5 w-3.5 mt-0.5 shrink-0 text-purple-500" />
          <p className="text-xs">{turn.agent_text}</p>
        </div>
      )}

      {turn.tool_calls?.length > 0 && (
        <div className="space-y-1">
          {turn.tool_calls.map((tc, i) => (
            <div
              key={i}
              className="flex items-center gap-2 rounded bg-muted px-2 py-1 text-[10px]"
            >
              <Wrench className="h-3 w-3 shrink-0 text-orange-500" />
              <span className="font-mono">{tc.tool_name}</span>
              <Badge
                variant={tc.status === "success" ? "default" : "destructive"}
                className="text-[9px] ml-auto"
              >
                {tc.status}
              </Badge>
              <span className="text-muted-foreground">{tc.duration_ms}ms</span>
            </div>
          ))}
        </div>
      )}

      <div className="flex gap-4 text-[10px] text-muted-foreground">
        {turn.stt_latency_ms != null && <span>STT: {turn.stt_latency_ms}ms</span>}
        {turn.llm_latency_ms != null && <span>LLM: {turn.llm_latency_ms}ms</span>}
        {turn.tts_latency_ms != null && <span>TTS: {turn.tts_latency_ms}ms</span>}
      </div>
    </div>
  );
}
