"use client";

import { useState } from "react";
import { ChevronDown, ChevronRight, Clock, MessageSquare } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { SessionDetail } from "./session-detail";
import type { AgentSession, SessionStatus } from "@/lib/api/types";

function statusVariant(
  status: SessionStatus
): "default" | "secondary" | "destructive" | "outline" {
  switch (status) {
    case "active":
      return "default";
    case "ended":
      return "secondary";
    case "error":
      return "destructive";
    default:
      return "outline";
  }
}

function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`;
  const secs = Math.floor(ms / 1000);
  if (secs < 60) return `${secs}s`;
  const mins = Math.floor(secs / 60);
  const remaining = secs % 60;
  return `${mins}m ${remaining}s`;
}

interface SessionListProps {
  sessions: AgentSession[] | undefined;
  isLoading: boolean;
}

export function SessionList({ sessions, isLoading }: SessionListProps) {
  const [expandedId, setExpandedId] = useState<string | null>(null);

  if (isLoading) {
    return (
      <div className="space-y-2">
        {Array.from({ length: 5 }).map((_, i) => (
          <Skeleton key={i} className="h-12 w-full" />
        ))}
      </div>
    );
  }

  if (!sessions?.length) {
    return (
      <div className="flex flex-col items-center justify-center py-12">
        <MessageSquare className="h-10 w-10 text-muted-foreground/50 mb-3" />
        <p className="text-sm text-muted-foreground">No sessions yet</p>
      </div>
    );
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead className="w-8" />
          <TableHead>Session</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>Turns</TableHead>
          <TableHead>Duration</TableHead>
          <TableHead>Avg Latency</TableHead>
          <TableHead>Started</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {sessions.map((session) => {
          const isExpanded = expandedId === session.session_id;
          return (
            <>
              <TableRow
                key={session.session_id}
                className="cursor-pointer"
                onClick={() =>
                  setExpandedId(isExpanded ? null : session.session_id)
                }
              >
                <TableCell>
                  {isExpanded ? (
                    <ChevronDown className="h-3.5 w-3.5" />
                  ) : (
                    <ChevronRight className="h-3.5 w-3.5" />
                  )}
                </TableCell>
                <TableCell className="font-mono text-xs">
                  {session.session_id.slice(0, 12)}...
                </TableCell>
                <TableCell>
                  <Badge variant={statusVariant(session.status)}>
                    {session.status}
                  </Badge>
                </TableCell>
                <TableCell>{session.turn_count}</TableCell>
                <TableCell>
                  <span className="flex items-center gap-1 text-xs">
                    <Clock className="h-3 w-3" />
                    {formatDuration(session.total_duration_ms)}
                  </span>
                </TableCell>
                <TableCell className="text-xs">
                  {session.avg_turn_latency_ms
                    ? `${session.avg_turn_latency_ms}ms`
                    : "-"}
                </TableCell>
                <TableCell className="text-xs">
                  {new Date(session.started_at).toLocaleString()}
                </TableCell>
              </TableRow>
              {isExpanded && (
                <TableRow key={`${session.session_id}-detail`}>
                  <TableCell colSpan={7} className="p-0 bg-muted/30">
                    <SessionDetail sessionId={session.session_id} />
                  </TableCell>
                </TableRow>
              )}
            </>
          );
        })}
      </TableBody>
    </Table>
  );
}
