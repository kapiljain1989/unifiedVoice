"use client";

import { useState } from "react";
import { Eye, PhoneCall, Users, Activity } from "lucide-react";
import { useActiveSessions, useQueues, useAgentDirectory, useGatewayHealth } from "@/hooks/use-console";
import { StatusDot, ConsoleBadge } from "@/components/console/Primitives";
import { QueueMonitor } from "@/components/console/QueueMonitor";
import type { QueueCaller } from "@/lib/api/console-types";

function formatDuration(seconds: number) {
  const m = Math.floor(seconds / 60);
  const s = seconds % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

export default function SupervisorPage() {
  const { data: sessions = [] } = useActiveSessions();
  const { data: queues = [] } = useQueues();
  const { data: agents = [] } = useAgentDirectory();
  const { data: health } = useGatewayHealth();

  const totalWaiting = queues.reduce((s, q) => s + q.callers.length, 0);
  const availableAgents = agents.filter((a) => a.status === "Available").length;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Supervisor</h1>
          <p className="text-sm text-muted-foreground">Monitor active calls, queues, and agent status</p>
        </div>
        <div className="flex items-center gap-2">
          <StatusDot status={health?.status === "ok" ? "Available" : "Busy"} size={8} pulse={health?.status === "ok"} />
          <span className="text-sm text-muted-foreground">
            Gateway: {health?.status || "unknown"} — {health?.sessions || 0} sessions
          </span>
        </div>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-4 gap-4">
        <div className="rounded-lg border bg-card p-4">
          <div className="flex items-center gap-2 text-muted-foreground mb-2">
            <PhoneCall className="h-4 w-4" />
            <span className="text-sm font-medium">Active Calls</span>
          </div>
          <span className="text-3xl font-semibold">{sessions.length}</span>
        </div>
        <div className="rounded-lg border bg-card p-4">
          <div className="flex items-center gap-2 text-muted-foreground mb-2">
            <Users className="h-4 w-4" />
            <span className="text-sm font-medium">In Queue</span>
          </div>
          <span className={`text-3xl font-semibold ${totalWaiting > 6 ? "text-destructive" : ""}`}>{totalWaiting}</span>
        </div>
        <div className="rounded-lg border bg-card p-4">
          <div className="flex items-center gap-2 text-muted-foreground mb-2">
            <Activity className="h-4 w-4" />
            <span className="text-sm font-medium">Available Agents</span>
          </div>
          <span className="text-3xl font-semibold">{availableAgents}</span>
        </div>
        <div className="rounded-lg border bg-card p-4">
          <div className="flex items-center gap-2 text-muted-foreground mb-2">
            <Eye className="h-4 w-4" />
            <span className="text-sm font-medium">Total Agents</span>
          </div>
          <span className="text-3xl font-semibold">{agents.length}</span>
        </div>
      </div>

      <div className="grid grid-cols-2 gap-6">
        {/* Active Calls */}
        <div className="rounded-lg border bg-card">
          <div className="p-4 border-b">
            <h2 className="text-sm font-semibold">Active Calls</h2>
          </div>
          <div className="p-4">
            {sessions.length === 0 ? (
              <p className="text-sm text-muted-foreground text-center py-8">No active calls</p>
            ) : (
              <div className="space-y-3">
                {sessions.map((s) => (
                  <div key={s.call_id} className="flex items-center justify-between p-3 rounded-md border">
                    <div>
                      <div className="text-sm font-medium">{s.caller || "Unknown"}</div>
                      <div className="text-xs text-muted-foreground">
                        Agent: {s.agent || "—"} — {formatDuration(s.duration)}
                      </div>
                    </div>
                    <div className="flex items-center gap-2">
                      {s.voice_sentiment && (
                        <ConsoleBadge color={
                          s.voice_sentiment.frustration > 0.6 ? "rose" :
                          s.voice_sentiment.agitation > 0.5 ? "amber" : "emerald"
                        }>
                          {s.voice_sentiment.frustration > 0.6 ? "FRUSTRATED" :
                           s.voice_sentiment.agitation > 0.5 ? "AGITATED" : "OK"}
                        </ConsoleBadge>
                      )}
                      <span className="text-xs font-mono text-muted-foreground">{s.call_id.slice(0, 8)}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* Agent Directory */}
        <div className="rounded-lg border bg-card">
          <div className="p-4 border-b">
            <h2 className="text-sm font-semibold">Agent Status</h2>
          </div>
          <div className="p-4 space-y-2">
            {agents.map((a) => (
              <div key={a.id} className="flex items-center justify-between p-2 rounded-md">
                <div className="flex items-center gap-3">
                  <StatusDot status={a.status} size={8} pulse={a.status === "Available"} />
                  <div>
                    <div className="text-sm font-medium">{a.name}</div>
                    <div className="text-xs text-muted-foreground">{a.department} — x{a.ext}</div>
                  </div>
                </div>
                <div className="text-xs text-muted-foreground">
                  {a.activeCalls > 0 && <span className="text-primary">{a.activeCalls} call(s)</span>}
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Queue Monitor */}
      <div className="rounded-lg border bg-card">
        <div className="p-4 border-b">
          <h2 className="text-sm font-semibold">Queue Monitor</h2>
        </div>
        <div className="p-4">
          <QueueMonitor queues={queues} onPickCall={() => {}} callActive={true} />
        </div>
      </div>
    </div>
  );
}
