"use client";

import { useState } from "react";
import { PhoneCall, Search, ArrowUpDown, Clock, PhoneIncoming, PhoneOutgoing } from "lucide-react";
import { Input } from "@/components/ui/input";
import { useCallHistory } from "@/hooks/use-console";

function formatDuration(seconds: number) {
  if (!seconds) return "—";
  const m = Math.floor(seconds / 60);
  const s = seconds % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

function formatDate(dateStr: string) {
  if (!dateStr) return "—";
  return new Date(dateStr).toLocaleString();
}

export default function CallsPage() {
  const { data: calls = [], isLoading } = useCallHistory();
  const [search, setSearch] = useState("");
  const [sortField, setSortField] = useState<"started_at" | "duration">("started_at");
  const [sortDir, setSortDir] = useState<"asc" | "desc">("desc");

  const filtered = calls
    .filter((c) => {
      if (!search) return true;
      const q = search.toLowerCase();
      return (
        c.caller_number?.toLowerCase().includes(q) ||
        c.dialed_number?.toLowerCase().includes(q) ||
        c.call_id?.toLowerCase().includes(q) ||
        c.status?.toLowerCase().includes(q)
      );
    })
    .sort((a, b) => {
      const va = sortField === "duration" ? (a.duration || 0) : (a.started_at || "");
      const vb = sortField === "duration" ? (b.duration || 0) : (b.started_at || "");
      if (va < vb) return sortDir === "asc" ? -1 : 1;
      if (va > vb) return sortDir === "asc" ? 1 : -1;
      return 0;
    });

  function toggleSort(field: "started_at" | "duration") {
    if (sortField === field) {
      setSortDir((d) => (d === "asc" ? "desc" : "asc"));
    } else {
      setSortField(field);
      setSortDir("desc");
    }
  }

  const statusColor: Record<string, string> = {
    completed: "text-emerald-500",
    active: "text-cyan-500",
    failed: "text-destructive",
    missed: "text-amber-500",
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Call History</h1>
        <p className="text-sm text-muted-foreground">Browse and search past calls</p>
      </div>

      <div className="flex items-center gap-4">
        <div className="relative flex-1 max-w-sm">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="Search by number, call ID, or status..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="pl-9"
          />
        </div>
        <span className="text-sm text-muted-foreground">{filtered.length} calls</span>
      </div>

      <div className="rounded-lg border bg-card">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-muted-foreground">
                <th className="px-4 py-3 text-left font-medium">Direction</th>
                <th className="px-4 py-3 text-left font-medium">Caller</th>
                <th className="px-4 py-3 text-left font-medium">Dialed</th>
                <th className="px-4 py-3 text-left font-medium">Status</th>
                <th className="px-4 py-3 text-left font-medium">Mode</th>
                <th className="px-4 py-3 text-left font-medium cursor-pointer select-none" onClick={() => toggleSort("duration")}>
                  <span className="flex items-center gap-1">Duration <ArrowUpDown className="h-3 w-3" /></span>
                </th>
                <th className="px-4 py-3 text-left font-medium cursor-pointer select-none" onClick={() => toggleSort("started_at")}>
                  <span className="flex items-center gap-1">Started <ArrowUpDown className="h-3 w-3" /></span>
                </th>
              </tr>
            </thead>
            <tbody>
              {isLoading ? (
                <tr><td colSpan={7} className="px-4 py-12 text-center text-muted-foreground">Loading...</td></tr>
              ) : filtered.length === 0 ? (
                <tr><td colSpan={7} className="px-4 py-12 text-center text-muted-foreground">No calls found</td></tr>
              ) : (
                filtered.map((c) => (
                  <tr key={c.id} className="border-b last:border-0 hover:bg-muted/50 transition-colors">
                    <td className="px-4 py-3">
                      {c.direction === "inbound" ? (
                        <PhoneIncoming className="h-4 w-4 text-cyan-500" />
                      ) : (
                        <PhoneOutgoing className="h-4 w-4 text-emerald-500" />
                      )}
                    </td>
                    <td className="px-4 py-3 font-mono text-xs">{c.caller_number || "—"}</td>
                    <td className="px-4 py-3 font-mono text-xs">{c.dialed_number || "—"}</td>
                    <td className="px-4 py-3">
                      <span className={`text-xs font-medium ${statusColor[c.status] || "text-muted-foreground"}`}>
                        {c.status}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-xs text-muted-foreground">{c.mode || "—"}</td>
                    <td className="px-4 py-3 font-mono text-xs">{formatDuration(c.duration)}</td>
                    <td className="px-4 py-3 text-xs text-muted-foreground">{formatDate(c.started_at)}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
