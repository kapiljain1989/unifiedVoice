"use client";

import { useState, useEffect } from "react";
import { ChevronRight, PhoneIncoming } from "lucide-react";
import type { QueueData, QueueCaller } from "@/lib/api/console-types";

function formatTime(seconds: number) {
  const m = Math.floor(seconds / 60);
  const s = seconds % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

export function QueueMonitor({
  queues,
  onPickCall,
  callActive,
}: {
  queues: QueueData[];
  onPickCall: (caller: QueueCaller, queueName: string) => void;
  callActive: boolean;
}) {
  const [expandedQueue, setExpandedQueue] = useState<string | null>(null);
  const [tick, setTick] = useState(0);

  useEffect(() => {
    const iv = setInterval(() => setTick(t => t + 1), 1000);
    return () => clearInterval(iv);
  }, []);

  const callerFingerprint = queues.map(q => (q.callers||[]).map(c => c.id).join(",")).join("|");
  useEffect(() => { setTick(0); }, [callerFingerprint]);

  return (
    <div className="space-y-2">
      {queues.map((q) => {
        const waiting = q.callers.length;
        const maxWaitSec =
          waiting > 0 ? Math.max(...q.callers.map((c) => c.waitSec + tick)) : 0;
        const maxWait = formatTime(maxWaitSec);
        const slaColor =
          q.sla >= 90 ? "emerald" : q.sla >= 75 ? "amber" : "rose";
        const slaText: Record<string, string> = {
          emerald: "text-emerald-500",
          amber: "text-amber-500",
          rose: "text-rose-500",
        };
        const slaBg: Record<string, string> = {
          emerald: "bg-emerald-500",
          amber: "bg-amber-500",
          rose: "bg-rose-500",
        };
        const isExpanded = expandedQueue === q.name;

        return (
          <div
            key={q.name}
            className="rounded-lg bg-muted/50 border border-border overflow-hidden"
          >
            <button
              onClick={() => setExpandedQueue(isExpanded ? null : q.name)}
              className="w-full px-3 py-2.5 text-left hover:bg-muted/80 transition-colors"
            >
              <div className="flex items-center justify-between mb-1.5">
                <div className="flex items-center gap-1.5">
                  <ChevronRight
                    size={11}
                    strokeWidth={2}
                    className={`text-muted-foreground transition-transform duration-200 ${isExpanded ? "rotate-90" : ""}`}
                  />
                  <span className="text-xs font-medium text-foreground">
                    {q.name}
                  </span>
                </div>
                <span
                  className={`text-[10px] font-mono font-semibold ${waiting > 3 ? "text-rose-500" : waiting > 0 ? "text-amber-500" : "text-emerald-500"}`}
                >
                  {waiting} waiting
                </span>
              </div>
              <div className="flex items-center gap-3 text-[10px] font-mono text-muted-foreground pl-4">
                <span>
                  Max:{" "}
                  <span
                    className={
                      maxWaitSec > 300
                        ? "text-rose-500"
                        : maxWaitSec > 180
                          ? "text-amber-500"
                          : "text-muted-foreground"
                    }
                  >
                    {maxWait}
                  </span>
                </span>
                <span>Avg: {q.avgHandle}</span>
                <span className="ml-auto">
                  SLA:{" "}
                  <span className={slaText[slaColor]}>{q.sla}%</span>
                </span>
              </div>
              <div className="mt-1.5 h-1 rounded-full bg-muted overflow-hidden ml-4">
                <div
                  className={`h-full rounded-full ${slaBg[slaColor]} transition-all duration-500`}
                  style={{ width: `${q.sla}%` }}
                />
              </div>
            </button>

            {isExpanded && q.callers.length > 0 && (
              <div className="border-t border-border animate-[slide-up_0.3s_ease-out]">
                {[...q.callers]
                  .sort((a, b) => {
                    const priOrder: Record<string, number> = { high: 0, normal: 1, low: 2 };
                    const pa = priOrder[a.priority] ?? 1;
                    const pb = priOrder[b.priority] ?? 1;
                    if (pa !== pb) return pa - pb;
                    return a.id.localeCompare(b.id);
                  })
                  .map((caller, idx) => {
                    const callerWait = caller.waitSec + tick;
                    const waitColor =
                      callerWait > 300
                        ? "text-rose-500"
                        : callerWait > 180
                          ? "text-amber-500"
                          : "text-muted-foreground";
                    const prioStyle: Record<string, string> = {
                      high: "bg-rose-500/15 text-rose-600 dark:text-rose-400 border-rose-500/20",
                      normal:
                        "bg-muted text-muted-foreground border-border",
                      low: "bg-muted/50 text-muted-foreground/60 border-border",
                    };
                    return (
                      <div
                        key={caller.id}
                        className="px-3 py-2 flex items-center gap-2 border-b border-border last:border-0 group hover:bg-muted/50 transition-colors"
                      >
                        <span className="w-5 text-[10px] font-mono text-muted-foreground shrink-0 text-center">{idx + 1}</span>
                        <div className="flex-1 min-w-0">
                          <div className="flex items-center gap-2 mb-0.5">
                            <span className="text-[11px] font-mono text-foreground">
                              {caller.number}
                            </span>
                            {caller.priority !== "normal" && (
                              <span
                                className={`inline-flex items-center px-1.5 py-0 rounded border text-[8px] font-mono font-semibold tracking-wider ${prioStyle[caller.priority]}`}
                              >
                                {caller.priority === "high" ? "HIGH" : "LOW"}
                              </span>
                            )}
                          </div>
                          <div className="flex items-center gap-2">
                            <span className="text-[10px] text-muted-foreground truncate">
                              {caller.reason}
                            </span>
                            <span
                              className={`text-[10px] font-mono font-semibold shrink-0 ${waitColor}`}
                            >
                              {formatTime(callerWait)}
                            </span>
                          </div>
                        </div>
                        <button
                          onClick={(e) => {
                            e.stopPropagation();
                            onPickCall(caller, q.name);
                          }}
                          disabled={callActive}
                          className={`shrink-0 flex items-center gap-1 px-2.5 py-1.5 rounded-lg border text-[10px] font-mono tracking-wider transition-all active:scale-95 ${
                            callActive
                              ? "bg-muted text-muted-foreground/40 border-border cursor-not-allowed"
                              : "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20 hover:bg-emerald-500/20 shadow-[0_0_20px_rgba(16,185,129,0.12)]"
                          }`}
                          title={
                            callActive
                              ? "End current call first"
                              : `Pick up ${caller.number}`
                          }
                        >
                          <PhoneIncoming size={12} strokeWidth={2} />
                          PICK
                        </button>
                      </div>
                    );
                  })}
              </div>
            )}

            {isExpanded && q.callers.length === 0 && (
              <div className="border-t border-border px-3 py-3 text-center animate-[fade-in_0.2s_ease-out]">
                <span className="text-[10px] font-mono text-muted-foreground">
                  Queue empty
                </span>
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}
