"use client";

import { useState } from "react";
import { X } from "lucide-react";
import { DEPARTMENTS } from "@/lib/api/console-types";
import type { TeamMember } from "@/lib/api/console-types";
import { Input } from "@/components/ui/input";
import { StatusDot } from "./Primitives";

export function TransferPanel({
  visible,
  agents,
  onBlindTransfer,
  onAttendedTransfer,
  onClose,
}: {
  visible: boolean;
  agents: TeamMember[];
  onBlindTransfer: (target: string) => void;
  onAttendedTransfer: (target: string) => void;
  onClose: () => void;
}) {
  const [mode, setMode] = useState<"blind" | "attended">("blind");
  const [search, setSearch] = useState("");

  if (!visible) return null;

  const available = agents.filter(
    (a) =>
      a.status === "Available" &&
      a.name.toLowerCase().includes(search.toLowerCase()),
  );

  const handleTransfer = (target: string) => {
    if (mode === "blind") onBlindTransfer(target);
    else onAttendedTransfer(target);
  };

  return (
    <div className="animate-[slide-up_0.3s_ease-out] bg-card border border-border rounded-xl p-4">
      <div className="flex items-center justify-between mb-3">
        <span className="text-[10px] font-mono text-muted-foreground tracking-wider">
          TRANSFER CALL
        </span>
        <button
          onClick={onClose}
          className="text-muted-foreground hover:text-foreground"
        >
          <X size={14} />
        </button>
      </div>

      <div className="flex gap-1 mb-3 p-0.5 rounded-lg bg-muted">
        {(["blind", "attended"] as const).map((m) => (
          <button
            key={m}
            onClick={() => setMode(m)}
            className={`flex-1 py-1.5 rounded-md text-[10px] font-mono tracking-wider transition-colors ${mode === m ? "bg-cyan-500/15 text-cyan-600 dark:text-cyan-400" : "text-muted-foreground hover:text-foreground"}`}
          >
            {m === "blind" ? "BLIND" : "ATTENDED"}
          </button>
        ))}
      </div>

      <div className="flex gap-1.5 mb-3 flex-wrap">
        {DEPARTMENTS.map((d) => (
          <button
            key={d}
            onClick={() => handleTransfer(d)}
            className="px-2.5 py-1 rounded-md bg-muted border border-border text-[10px] font-mono text-muted-foreground hover:text-cyan-600 dark:hover:text-cyan-400 hover:border-cyan-500/20 transition-colors"
          >
            {d}
          </button>
        ))}
      </div>

      <Input
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        placeholder="Search agents..."
        className="mb-2 font-mono"
      />

      <div className="max-h-32 overflow-y-auto space-y-1">
        {available.map((a) => (
          <button
            key={a.id}
            onClick={() => handleTransfer(a.name)}
            className="w-full flex items-center gap-2 px-2 py-1.5 rounded-md hover:bg-muted/50 transition-colors text-left"
          >
            <StatusDot status={a.status} size={6} />
            <span className="text-xs text-foreground">{a.name}</span>
            <span className="text-[10px] font-mono text-muted-foreground ml-auto">
              x{a.ext}
            </span>
          </button>
        ))}
      </div>
    </div>
  );
}
