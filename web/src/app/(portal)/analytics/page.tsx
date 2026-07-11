"use client";

import { useState, useMemo } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import {
  Phone,
  PhoneIncoming,
  PhoneOutgoing,
  Clock,
  Mic,
  Volume2,
  Radio,
  Zap,
  HardDrive,
  Users,
  UserCheck,
  PhoneCall,
  Bot,
  Activity,
  AlertCircle,
  Star,
  DollarSign,
  PhoneForwarded,
} from "lucide-react";
import {
  BarChart,
  Bar,
  LineChart,
  Line,
  AreaChart,
  Area,
  PieChart,
  Pie,
  Cell,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from "recharts";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Progress,
  ProgressIndicator,
  ProgressTrack,
} from "@/components/ui/progress";
import { cn } from "@/lib/utils";
import { useQueries } from "@tanstack/react-query";
import { useQuotaStatus, useDailyUsage } from "@/hooks/use-billing";
import { useCallHistory, useAgentDirectory, useAgentPerformance } from "@/hooks/use-console";
import { useTTSRequests } from "@/hooks/use-tts";
import { useAgents } from "@/hooks/use-agents";
import { fetchAgentAnalytics } from "@/lib/api/agents";
import { getCampaignStats } from "@/lib/api/console";
import type { Agent, AgentAnalytics } from "@/lib/api/types";
import type { CampaignStats, CampaignTaskEntry } from "@/lib/api/console";

const PIE_COLORS = ["#6366f1", "#22c55e", "#f59e0b", "#ef4444", "#8b5cf6", "#06b6d4"];

function defaultFrom() {
  const d = new Date();
  d.setDate(d.getDate() - 30);
  return d.toISOString().slice(0, 10);
}

function defaultTo() {
  return new Date().toISOString().slice(0, 10);
}

function StatCard({
  icon: Icon,
  label,
  value,
  sub,
  warn,
}: {
  icon: React.ComponentType<{ className?: string }>;
  label: string;
  value: string;
  sub?: string;
  warn?: boolean;
}) {
  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle className="text-sm font-medium text-muted-foreground flex items-center gap-1.5">
          <Icon className="h-3.5 w-3.5" />
          {label}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <p className={`text-2xl font-bold ${warn ? "text-destructive" : ""}`}>{value}</p>
        {sub && <p className="text-xs text-muted-foreground mt-1">{sub}</p>}
      </CardContent>
    </Card>
  );
}

function fmtNumber(n: number) {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return n.toLocaleString();
}

function fmtStorage(bytes: number) {
  const gb = bytes / (1024 * 1024 * 1024);
  if (gb >= 1) return `${gb.toFixed(1)} GB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function fmtDuration(s: number) {
  if (s <= 0) return "—";
  if (s >= 3600) return `${Math.floor(s / 3600)}h ${Math.round((s % 3600) / 60)}m`;
  if (s >= 60) return `${Math.floor(s / 60)}m ${Math.round(s % 60)}s`;
  return `${Math.round(s)}s`;
}

function getQuota(resources: { resource: string; used: number; limit: number; percent: number }[], name: string) {
  return resources.find((r) => r.resource === name);
}

/* ── Calls Tab ── */

function CallsTab() {
  const { data: calls, isLoading } = useCallHistory();

  const stats = useMemo(() => {
    if (!calls || calls.length === 0) return null;
    const total = calls.length;
    const inbound = calls.filter((c) => c.direction === "inbound").length;
    const outbound = calls.filter((c) => c.direction === "outbound").length;
    const avgDuration = calls.reduce((sum, c) => sum + (c.duration || 0), 0) / total;
    const completed = calls.filter((c) => c.status === "completed").length;
    const failed = calls.filter((c) => c.status === "failed").length;
    const positive = calls.filter((c) => c.sentiment === "positive").length;
    const negative = calls.filter((c) => c.sentiment === "negative").length;
    const neutral = calls.filter((c) => c.sentiment === "neutral").length;
    return { total, inbound, outbound, avgDuration, completed, failed, positive, negative, neutral };
  }, [calls]);

  const directionData = useMemo(() => {
    if (!stats) return [];
    return [
      { name: "Inbound", value: stats.inbound },
      { name: "Outbound", value: stats.outbound },
    ].filter((d) => d.value > 0);
  }, [stats]);

  const statusData = useMemo(() => {
    if (!stats) return [];
    return [
      { name: "Completed", value: stats.completed },
      { name: "Failed", value: stats.failed },
      { name: "Other", value: stats.total - stats.completed - stats.failed },
    ].filter((d) => d.value > 0);
  }, [stats]);

  const sentimentData = useMemo(() => {
    if (!stats) return [];
    return [
      { name: "Positive", value: stats.positive },
      { name: "Neutral", value: stats.neutral },
      { name: "Negative", value: stats.negative },
    ].filter((d) => d.value > 0);
  }, [stats]);

  const callsByDay = useMemo(() => {
    if (!calls || calls.length === 0) return [];
    const dayMap = new Map<string, { inbound: number; outbound: number }>();
    for (const c of calls) {
      const day = new Date(c.started_at).toLocaleDateString("en-US", { month: "short", day: "numeric" });
      const entry = dayMap.get(day) || { inbound: 0, outbound: 0 };
      if (c.direction === "inbound") entry.inbound++;
      else entry.outbound++;
      dayMap.set(day, entry);
    }
    return Array.from(dayMap.entries())
      .map(([day, v]) => ({ day, ...v }))
      .reverse()
      .slice(-14);
  }, [calls]);

  const durationTrend = useMemo(() => {
    if (!calls || calls.length === 0) return [];
    return calls
      .filter((c) => c.started_at && c.duration)
      .sort((a, b) => new Date(a.started_at).getTime() - new Date(b.started_at).getTime())
      .slice(-30)
      .map((c) => ({
        date: new Date(c.started_at).toLocaleDateString("en-US", { month: "short", day: "numeric" }),
        duration: Math.round((c.duration || 0) / 60 * 10) / 10,
      }));
  }, [calls]);

  const durationDistribution = useMemo(() => {
    if (!calls || calls.length === 0) return [];
    const buckets = [
      { label: "< 1m", min: 0, max: 60, count: 0 },
      { label: "1–3m", min: 60, max: 180, count: 0 },
      { label: "3–5m", min: 180, max: 300, count: 0 },
      { label: "5–10m", min: 300, max: 600, count: 0 },
      { label: "10m+", min: 600, max: Infinity, count: 0 },
    ];
    for (const c of calls) {
      const d = c.duration || 0;
      const b = buckets.find((b) => d >= b.min && d < b.max);
      if (b) b.count++;
    }
    return buckets.map((b) => ({ range: b.label, calls: b.count }));
  }, [calls]);

  const modeData = useMemo(() => {
    if (!calls || calls.length === 0) return [];
    const modeMap = new Map<string, number>();
    for (const c of calls) {
      const m = c.mode || "unknown";
      modeMap.set(m, (modeMap.get(m) || 0) + 1);
    }
    return Array.from(modeMap.entries())
      .map(([name, value]) => ({ name, value }))
      .sort((a, b) => b.value - a.value);
  }, [calls]);

  if (isLoading) return <Skeleton className="h-60 w-full" />;

  return (
    <div className="space-y-4">
      {stats && (
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-6 gap-4">
          <StatCard icon={Phone} label="Total Calls" value={String(stats.total)} />
          <StatCard icon={PhoneIncoming} label="Inbound" value={String(stats.inbound)} />
          <StatCard icon={PhoneOutgoing} label="Outbound" value={String(stats.outbound)} />
          <StatCard icon={Clock} label="Avg Duration" value={fmtDuration(stats.avgDuration)} />
          <StatCard icon={UserCheck} label="Completed" value={String(stats.completed)} sub={`${stats.total > 0 ? Math.round((stats.completed / stats.total) * 100) : 0}% success`} />
          <StatCard icon={PhoneCall} label="Positive" value={String(stats.positive)} sub={`${stats.total > 0 ? Math.round((stats.positive / stats.total) * 100) : 0}% of calls`} />
        </div>
      )}

      {/* Row 1: Call Volume by Day + Duration Trend */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {callsByDay.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Call Volume by Day</CardTitle></CardHeader>
            <CardContent>
              <ResponsiveContainer width="100%" height={250}>
                <BarChart data={callsByDay}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="day" tick={{ fontSize: 10 }} angle={-30} textAnchor="end" height={50} />
                  <YAxis allowDecimals={false} />
                  <Tooltip />
                  <Legend />
                  <Bar dataKey="inbound" name="Inbound" fill="#6366f1" stackId="a" radius={[0, 0, 0, 0]} />
                  <Bar dataKey="outbound" name="Outbound" fill="#22c55e" stackId="a" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}

        {durationTrend.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Call Duration Trend (min)</CardTitle></CardHeader>
            <CardContent>
              <ResponsiveContainer width="100%" height={250}>
                <AreaChart data={durationTrend}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="date" tick={{ fontSize: 10 }} angle={-30} textAnchor="end" height={50} />
                  <YAxis allowDecimals={false} />
                  <Tooltip formatter={(v) => `${v} min`} />
                  <Area type="monotone" dataKey="duration" stroke="#6366f1" fill="#6366f1" fillOpacity={0.2} />
                </AreaChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
      </div>

      {/* Row 2: Direction Pie + Status Pie + Sentiment Pie */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        {directionData.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Call Direction</CardTitle></CardHeader>
            <CardContent className="flex justify-center">
              <ResponsiveContainer width="100%" height={220}>
                <PieChart>
                  <Pie data={directionData} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={70} label>
                    {directionData.map((_, i) => (
                      <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
        {statusData.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Call Status</CardTitle></CardHeader>
            <CardContent className="flex justify-center">
              <ResponsiveContainer width="100%" height={220}>
                <PieChart>
                  <Pie data={statusData} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={70} label>
                    {statusData.map((_, i) => (
                      <Cell key={i} fill={PIE_COLORS[(i + 2) % PIE_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
        {sentimentData.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Call Sentiment</CardTitle></CardHeader>
            <CardContent className="flex justify-center">
              <ResponsiveContainer width="100%" height={220}>
                <PieChart>
                  <Pie data={sentimentData} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={70} label>
                    {sentimentData.map((entry) => (
                      <Cell key={entry.name} fill={entry.name === "Positive" ? "#22c55e" : entry.name === "Negative" ? "#ef4444" : "#94a3b8"} />
                    ))}
                  </Pie>
                  <Tooltip />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
      </div>

      {/* Row 3: Duration Distribution + Call Mode */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {durationDistribution.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Duration Distribution</CardTitle></CardHeader>
            <CardContent>
              <ResponsiveContainer width="100%" height={220}>
                <BarChart data={durationDistribution}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="range" tick={{ fontSize: 11 }} />
                  <YAxis allowDecimals={false} />
                  <Tooltip />
                  <Bar dataKey="calls" name="Calls" fill="#8b5cf6" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
        {modeData.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Call Mode</CardTitle></CardHeader>
            <CardContent className="flex justify-center">
              <ResponsiveContainer width="100%" height={220}>
                <PieChart>
                  <Pie data={modeData} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={70} label>
                    {modeData.map((_, i) => (
                      <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
      </div>

      {/* Recent Calls Table */}
      <Card>
        <CardHeader><CardTitle className="text-sm">Recent Calls (Last 10)</CardTitle></CardHeader>
        <CardContent>
          {!calls || calls.length === 0 ? (
            <p className="text-muted-foreground text-sm py-8 text-center">No call records.</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Direction</TableHead>
                  <TableHead>Caller</TableHead>
                  <TableHead>Dialed</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Sentiment</TableHead>
                  <TableHead className="text-right">Duration</TableHead>
                  <TableHead>Date</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {calls.slice(0, 10).map((c) => (
                  <TableRow key={c.id}>
                    <TableCell>
                      <Badge variant={c.direction === "inbound" ? "default" : "outline"} className="text-xs">
                        {c.direction}
                      </Badge>
                    </TableCell>
                    <TableCell className="font-mono text-xs">{c.caller_number || "—"}</TableCell>
                    <TableCell className="font-mono text-xs">{c.dialed_number || "—"}</TableCell>
                    <TableCell>
                      <Badge
                        variant={c.status === "completed" ? "default" : c.status === "failed" ? "destructive" : "secondary"}
                        className="text-xs"
                      >
                        {c.status}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      {c.sentiment ? (
                        <span className={cn("text-xs font-medium",
                          c.sentiment === "positive" && "text-green-600",
                          c.sentiment === "negative" && "text-red-600",
                          c.sentiment === "neutral" && "text-muted-foreground",
                        )}>{c.sentiment}</span>
                      ) : <span className="text-xs text-muted-foreground">—</span>}
                    </TableCell>
                    <TableCell className="text-right text-xs">{c.duration ? fmtDuration(c.duration) : "—"}</TableCell>
                    <TableCell className="text-xs text-muted-foreground">
                      {new Date(c.started_at).toLocaleDateString()}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

/* ── Agents Tab (Per-Member Performance) ── */

const SENTIMENT_COLORS = { positive: "#22c55e", neutral: "#94a3b8", negative: "#ef4444" };

const STATUS_BADGE_VARIANT: Record<string, "default" | "destructive" | "outline" | "secondary"> = {
  Available: "default",
  "On Call": "secondary",
  Busy: "destructive",
  "On Break": "outline",
  "Wrap-up": "outline",
};

function AgentsTab() {
  const router = useRouter();
  const { data: perf, isLoading: perfLoading } = useAgentPerformance();
  const { data: directory } = useAgentDirectory();

  const totals = useMemo(() => {
    if (!perf || perf.length === 0) return null;
    const totalCalls = perf.reduce((s, a) => s + a.totalCalls, 0);
    const totalTalkMin = perf.reduce((s, a) => s + a.totalTalkMin, 0);
    const avgDuration = totalCalls > 0
      ? perf.reduce((s, a) => s + a.avgDurationSec * a.totalCalls, 0) / totalCalls
      : 0;
    const totalPos = perf.reduce((s, a) => s + a.sentimentPositive, 0);
    const totalNeu = perf.reduce((s, a) => s + a.sentimentNeutral, 0);
    const totalNeg = perf.reduce((s, a) => s + a.sentimentNegative, 0);
    const successRate = totalCalls > 0
      ? (perf.reduce((s, a) => s + a.completedCalls, 0) / totalCalls) * 100
      : 0;
    return { totalCalls, totalTalkMin, avgDuration, totalPos, totalNeu, totalNeg, successRate, agentCount: perf.length };
  }, [perf]);

  const sentimentPie = useMemo(() => {
    if (!totals) return [];
    return [
      { name: "Positive", value: totals.totalPos },
      { name: "Neutral", value: totals.totalNeu },
      { name: "Negative", value: totals.totalNeg },
    ].filter((d) => d.value > 0);
  }, [totals]);

  const callsPerAgent = useMemo(() => {
    if (!perf) return [];
    return perf
      .filter((a) => a.totalCalls > 0)
      .sort((a, b) => b.totalCalls - a.totalCalls)
      .slice(0, 10)
      .map((a) => ({
        name: a.agentName,
        completed: a.completedCalls,
        failed: a.failedCalls,
      }));
  }, [perf]);

  const talkTimePerAgent = useMemo(() => {
    if (!perf) return [];
    return perf
      .filter((a) => a.totalTalkMin > 0)
      .sort((a, b) => b.totalTalkMin - a.totalTalkMin)
      .slice(0, 10)
      .map((a) => ({
        name: a.agentName,
        minutes: a.totalTalkMin,
        avgSec: a.avgDurationSec,
      }));
  }, [perf]);

  const directoryMap = useMemo(() => {
    const map = new Map<string, { status: string; ext: string }>();
    if (directory) {
      for (const d of directory) map.set(d.name, { status: d.status, ext: d.ext });
    }
    return map;
  }, [directory]);

  if (perfLoading) return <Skeleton className="h-60 w-full" />;

  return (
    <div className="space-y-4">
      {totals && (
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-6 gap-4">
          <StatCard icon={Users} label="Agents" value={String(totals.agentCount)} />
          <StatCard icon={Phone} label="Total Calls" value={String(totals.totalCalls)} />
          <StatCard icon={Clock} label="Total Talk" value={`${totals.totalTalkMin}m`} />
          <StatCard icon={Clock} label="Avg Handle" value={fmtDuration(totals.avgDuration)} />
          <StatCard icon={UserCheck} label="Success Rate" value={`${totals.successRate.toFixed(1)}%`} />
          <StatCard
            icon={PhoneCall}
            label="Positive %"
            value={totals.totalCalls > 0 ? `${((totals.totalPos / totals.totalCalls) * 100).toFixed(0)}%` : "—"}
            sub={`${totals.totalPos} positive calls`}
          />
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {sentimentPie.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Overall Sentiment</CardTitle></CardHeader>
            <CardContent className="flex justify-center">
              <ResponsiveContainer width="100%" height={220}>
                <PieChart>
                  <Pie data={sentimentPie} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80} label>
                    {sentimentPie.map((entry, i) => (
                      <Cell key={i} fill={SENTIMENT_COLORS[entry.name.toLowerCase() as keyof typeof SENTIMENT_COLORS] || PIE_COLORS[i]} />
                    ))}
                  </Pie>
                  <Tooltip />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}

        {callsPerAgent.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Calls by Agent</CardTitle></CardHeader>
            <CardContent>
              <ResponsiveContainer width="100%" height={220}>
                <BarChart data={callsPerAgent} layout="vertical">
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis type="number" allowDecimals={false} />
                  <YAxis type="category" dataKey="name" width={100} tick={{ fontSize: 11 }} />
                  <Tooltip />
                  <Legend />
                  <Bar dataKey="completed" name="Completed" fill="#22c55e" stackId="a" />
                  <Bar dataKey="failed" name="Failed" fill="#ef4444" stackId="a" />
                </BarChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
      </div>

      {talkTimePerAgent.length > 0 && (
        <Card>
          <CardHeader><CardTitle className="text-sm">Talk Time by Agent (minutes)</CardTitle></CardHeader>
          <CardContent>
            <ResponsiveContainer width="100%" height={250}>
              <BarChart data={talkTimePerAgent}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="name" tick={{ fontSize: 11 }} angle={-30} textAnchor="end" height={60} />
                <YAxis allowDecimals={false} />
                <Tooltip formatter={(v, name) => [name === "minutes" ? `${v} min` : `${v}s`, name === "minutes" ? "Talk Time" : "Avg Handle"]} />
                <Bar dataKey="minutes" name="Talk Time" fill="#6366f1" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader><CardTitle className="text-sm">Agent Performance Leaderboard</CardTitle></CardHeader>
        <CardContent>
          {!perf || perf.length === 0 ? (
            <p className="text-muted-foreground text-sm py-8 text-center">No agent performance data.</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Agent</TableHead>
                  <TableHead>Dept</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Calls</TableHead>
                  <TableHead className="text-right">Completed</TableHead>
                  <TableHead className="text-right">Failed</TableHead>
                  <TableHead className="text-right">Avg Handle</TableHead>
                  <TableHead className="text-right">Talk Time</TableHead>
                  <TableHead className="text-center">Sentiment</TableHead>
                  <TableHead className="text-right">Score</TableHead>
                  <TableHead>Last Call</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {perf
                  .sort((a, b) => b.totalCalls - a.totalCalls)
                  .map((a) => {
                    const dir = directoryMap.get(a.agentName);
                    const total = a.sentimentPositive + a.sentimentNeutral + a.sentimentNegative;
                    const posPct = total > 0 ? Math.round((a.sentimentPositive / total) * 100) : 0;
                    const negPct = total > 0 ? Math.round((a.sentimentNegative / total) * 100) : 0;
                    return (
                      <TableRow key={a.agentId} className="cursor-pointer hover:bg-muted/50" onClick={() => router.push(`/analytics/member/${a.agentId}`)}>
                        <TableCell className="font-medium">
                          <Link href={`/analytics/member/${a.agentId}`} className="text-primary underline underline-offset-2 hover:text-primary/80" onClick={(e) => e.stopPropagation()}>
                            {a.agentName}
                          </Link>
                        </TableCell>
                        <TableCell className="text-xs">{a.department || "—"}</TableCell>
                        <TableCell>
                          {dir ? (
                            <Badge variant={STATUS_BADGE_VARIANT[dir.status] ?? "outline"} className="text-xs">
                              {dir.status}
                            </Badge>
                          ) : (
                            <span className="text-xs text-muted-foreground">—</span>
                          )}
                        </TableCell>
                        <TableCell className="text-right font-medium">{a.totalCalls}</TableCell>
                        <TableCell className="text-right text-xs">{a.completedCalls}</TableCell>
                        <TableCell className="text-right">
                          <span className={cn("text-xs", a.failedCalls > 0 && "text-destructive font-medium")}>
                            {a.failedCalls}
                          </span>
                        </TableCell>
                        <TableCell className="text-right text-xs">{fmtDuration(a.avgDurationSec)}</TableCell>
                        <TableCell className="text-right text-xs">{a.totalTalkMin}m</TableCell>
                        <TableCell>
                          <div className="flex items-center gap-1 justify-center">
                            <span className="text-[10px] text-green-600">{posPct}%</span>
                            <div className="w-16 h-1.5 rounded-full bg-muted overflow-hidden flex">
                              <div className="bg-green-500 h-full" style={{ width: `${posPct}%` }} />
                              <div className="bg-red-500 h-full" style={{ width: `${negPct}%` }} />
                            </div>
                            <span className="text-[10px] text-red-600">{negPct}%</span>
                          </div>
                        </TableCell>
                        <TableCell className="text-right">
                          {a.avgSatisfaction != null ? (
                            <span className={cn("text-xs font-medium", a.avgSatisfaction >= 3.5 ? "text-green-600" : "text-amber-600")}>
                              {a.avgSatisfaction.toFixed(1)}/5
                            </span>
                          ) : (
                            <span className="text-xs text-muted-foreground">—</span>
                          )}
                        </TableCell>
                        <TableCell className="text-xs text-muted-foreground">
                          {a.lastCallAt ? new Date(a.lastCallAt).toLocaleDateString() : "—"}
                        </TableCell>
                      </TableRow>
                    );
                  })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

/* ── STT & Streaming Tab ── */

function QuotaCard({ label, icon: Icon, resource, from, to, quota, formatValue }: {
  label: string;
  icon: React.ComponentType<{ className?: string }>;
  resource: string;
  from: string;
  to: string;
  quota?: { used: number; limit: number; percent: number };
  formatValue: (n: number) => string;
}) {
  const { data: daily, isLoading } = useDailyUsage(resource, from, to);

  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle className="text-sm flex items-center gap-1.5">
          <Icon className="h-4 w-4" />
          {label}
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        {quota && (
          <>
            <div className="flex justify-between text-xs">
              <span className="text-muted-foreground">{formatValue(quota.used)} used</span>
              <span className="text-muted-foreground">{formatValue(quota.limit)} limit</span>
            </div>
            <Progress value={quota.percent}>
              <ProgressTrack>
                <ProgressIndicator
                  className={cn(
                    quota.percent >= 90 ? "bg-destructive" : quota.percent >= 70 ? "bg-yellow-500" : "bg-primary"
                  )}
                />
              </ProgressTrack>
            </Progress>
            <p className="text-xs text-muted-foreground text-right">{quota.percent.toFixed(1)}%</p>
          </>
        )}
        {isLoading ? (
          <Skeleton className="h-28 w-full" />
        ) : daily && daily.length > 0 ? (
          <ResponsiveContainer width="100%" height={120}>
            <AreaChart data={daily}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="period" tick={{ fontSize: 10 }} />
              <Tooltip labelFormatter={(l) => String(l)} formatter={(v) => formatValue(Number(v))} />
              <Area type="monotone" dataKey="total" stroke="#6366f1" fill="#6366f1" fillOpacity={0.15} />
            </AreaChart>
          </ResponsiveContainer>
        ) : (
          <p className="text-muted-foreground text-[10px] py-4 text-center">No daily data.</p>
        )}
      </CardContent>
    </Card>
  );
}

function SttStreamingTab({ from, to, quotaResources }: {
  from: string;
  to: string;
  quotaResources: { resource: string; used: number; limit: number; percent: number }[];
}) {
  const sttDaily = useDailyUsage("stt_minutes", from, to);
  const streamingDaily = useDailyUsage("streaming_minutes", from, to);

  const combinedData = useMemo(() => {
    const byDay = new Map<string, { day: string; stt: number; streaming: number }>();
    for (const d of sttDaily.data ?? []) {
      byDay.set(d.period, { day: d.period, stt: d.total, streaming: 0 });
    }
    for (const d of streamingDaily.data ?? []) {
      const existing = byDay.get(d.period) ?? { day: d.period, stt: 0, streaming: 0 };
      existing.streaming = d.total;
      byDay.set(d.period, existing);
    }
    return Array.from(byDay.values()).sort((a, b) => a.day.localeCompare(b.day));
  }, [sttDaily.data, streamingDaily.data]);

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <QuotaCard
          label="STT Minutes"
          icon={Mic}
          resource="stt_minutes"
          from={from}
          to={to}
          quota={getQuota(quotaResources, "stt_minutes")}
          formatValue={(n) => `${n.toFixed(1)} min`}
        />
        <QuotaCard
          label="Streaming Minutes"
          icon={Radio}
          resource="streaming_minutes"
          from={from}
          to={to}
          quota={getQuota(quotaResources, "streaming_minutes")}
          formatValue={(n) => `${n.toFixed(1)} min`}
        />
      </div>

      <Card>
        <CardHeader><CardTitle className="text-sm">STT vs Streaming — Daily Trend</CardTitle></CardHeader>
        <CardContent>
          {combinedData.length > 0 ? (
            <ResponsiveContainer width="100%" height={280}>
              <LineChart data={combinedData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="day" tick={{ fontSize: 11 }} />
                <YAxis />
                <Tooltip />
                <Legend />
                <Line type="monotone" dataKey="stt" name="STT Minutes" stroke="#6366f1" strokeWidth={2} dot={false} />
                <Line type="monotone" dataKey="streaming" name="Streaming Minutes" stroke="#22c55e" strokeWidth={2} dot={false} />
              </LineChart>
            </ResponsiveContainer>
          ) : (
            <p className="text-muted-foreground text-sm py-8 text-center">No STT/streaming data for this period.</p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

/* ── TTS Tab ── */

function TtsTab({ from, to, quotaResources }: {
  from: string;
  to: string;
  quotaResources: { resource: string; used: number; limit: number; percent: number }[];
}) {
  const { data: ttsData, isLoading: ttsLoading } = useTTSRequests(25, 0);
  const ttsRequests = ttsData?.requests ?? [];

  return (
    <div className="space-y-4">
      <QuotaCard
        label="TTS Characters"
        icon={Volume2}
        resource="tts_characters"
        from={from}
        to={to}
        quota={getQuota(quotaResources, "tts_characters")}
        formatValue={fmtNumber}
      />

      <Card>
        <CardHeader><CardTitle className="text-sm">Recent TTS Requests</CardTitle></CardHeader>
        <CardContent>
          {ttsLoading ? (
            <Skeleton className="h-40 w-full" />
          ) : ttsRequests.length > 0 ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Text</TableHead>
                  <TableHead>Voice</TableHead>
                  <TableHead>Provider</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Characters</TableHead>
                  <TableHead>Date</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {ttsRequests.map((r) => (
                  <TableRow key={r.id}>
                    <TableCell className="text-xs max-w-[200px] truncate">{r.text}</TableCell>
                    <TableCell className="text-xs">{r.voice_id || "—"}</TableCell>
                    <TableCell className="text-xs">{r.provider || "—"}</TableCell>
                    <TableCell>
                      <Badge
                        variant={r.status === "completed" ? "default" : r.status === "failed" ? "destructive" : "secondary"}
                        className="text-xs"
                      >
                        {r.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-right text-xs">{r.characters?.toLocaleString() || "—"}</TableCell>
                    <TableCell className="text-xs text-muted-foreground">
                      {new Date(r.created_at).toLocaleDateString()}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p className="text-muted-foreground text-sm py-8 text-center">No TTS requests.</p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

/* ── Usage Tab ── */

function UsageTab({ from, to, quotaResources }: {
  from: string;
  to: string;
  quotaResources: { resource: string; used: number; limit: number; percent: number }[];
}) {
  const resources = [
    { label: "STT Minutes", icon: Mic, resource: "stt_minutes", fmt: (n: number) => `${n.toFixed(1)} min` },
    { label: "Streaming Minutes", icon: Radio, resource: "streaming_minutes", fmt: (n: number) => `${n.toFixed(1)} min` },
    { label: "TTS Characters", icon: Volume2, resource: "tts_characters", fmt: fmtNumber },
    { label: "API Calls", icon: Zap, resource: "api_calls", fmt: fmtNumber },
    { label: "Storage", icon: HardDrive, resource: "storage_bytes", fmt: fmtStorage },
  ];

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
      {resources.map((r) => (
        <QuotaCard
          key={r.resource}
          label={r.label}
          icon={r.icon}
          resource={r.resource}
          from={from}
          to={to}
          quota={getQuota(quotaResources, r.resource)}
          formatValue={r.fmt}
        />
      ))}
    </div>
  );
}

/* ── AI Agents Tab ── */

function AIAgentsTab({ from, to }: { from: string; to: string }) {
  const router = useRouter();
  const { data: agentsData, isLoading: agentsLoading } = useAgents();
  const allAgents = agentsData?.agents ?? [];

  const deployedAgents = useMemo(
    () => allAgents.filter((a) => a.status === "deployed"),
    [allAgents],
  );

  const analyticsQueries = useQueries({
    queries: deployedAgents.map((agent) => ({
      queryKey: ["agents", agent.agent_id, "analytics", from, to],
      queryFn: () => fetchAgentAnalytics(agent.agent_id, from, to),
      staleTime: 30_000,
      enabled: deployedAgents.length > 0,
    })),
  });

  const analyticsLoading = analyticsQueries.some((q) => q.isLoading);

  const campaignQueries = useQueries({
    queries: deployedAgents.map((agent) => ({
      queryKey: ["campaign-stats", agent.agent_id],
      queryFn: () => getCampaignStats(agent.agent_id).catch(() => null),
      staleTime: 30_000,
      enabled: deployedAgents.length > 0,
    })),
  });

  const agentAnalyticsMap = useMemo(() => {
    const map = new Map<string, AgentAnalytics>();
    deployedAgents.forEach((agent, i) => {
      const d = analyticsQueries[i]?.data;
      if (d) map.set(agent.agent_id, d);
    });
    return map;
  }, [deployedAgents, analyticsQueries]);

  const campaignMap = useMemo(() => {
    const map = new Map<string, CampaignStats>();
    deployedAgents.forEach((agent, i) => {
      const d = campaignQueries[i]?.data;
      if (d) map.set(agent.agent_id, d);
    });
    return map;
  }, [deployedAgents, campaignQueries]);

  const campaignTotals = useMemo(() => {
    let totalTasks = 0, completed = 0, failed = 0, inProgress = 0;
    let durationSum = 0, durationCount = 0;
    let activeCampaigns = 0;
    const allTasks: (CampaignTaskEntry & { agentName: string })[] = [];
    campaignMap.forEach((cs, agentId) => {
      if (cs.status === "running") activeCampaigns++;
      totalTasks += cs.summary.total;
      completed += cs.summary.completed;
      failed += cs.summary.failed;
      inProgress += cs.summary.in_progress;
      if (cs.summary.avg_duration_ms > 0) {
        durationSum += cs.summary.avg_duration_ms;
        durationCount++;
      }
      const agent = deployedAgents.find((a) => a.agent_id === agentId);
      for (const t of cs.task_log) {
        allTasks.push({ ...t, agentName: agent?.name ?? agentId });
      }
    });
    return {
      totalTasks, completed, failed, inProgress, activeCampaigns,
      avgDurationMs: durationCount > 0 ? Math.round(durationSum / durationCount) : 0,
      errorRate: totalTasks > 0 ? Math.round((failed / totalTasks) * 100 * 10) / 10 : 0,
      allTasks,
    };
  }, [campaignMap, deployedAgents]);

  const campaignByAgent = useMemo(() => {
    const data: { name: string; completed: number; failed: number; inProgress: number }[] = [];
    deployedAgents.forEach((agent) => {
      const cs = campaignMap.get(agent.agent_id);
      if (cs && cs.summary.total > 0) {
        data.push({
          name: agent.name.length > 15 ? agent.name.slice(0, 15) + "…" : agent.name,
          completed: cs.summary.completed,
          failed: cs.summary.failed,
          inProgress: cs.summary.in_progress,
        });
      }
    });
    return data.sort((a, b) => (b.completed + b.failed) - (a.completed + a.failed));
  }, [deployedAgents, campaignMap]);

  const campaignStatusPie = useMemo(() => {
    return [
      { name: "Completed", value: campaignTotals.completed },
      { name: "Failed", value: campaignTotals.failed },
      { name: "In Progress", value: campaignTotals.inProgress },
    ].filter((d) => d.value > 0);
  }, [campaignTotals]);

  const campaignDurationDist = useMemo(() => {
    const buckets = [
      { label: "< 30s", max: 30000, count: 0 },
      { label: "30s–1m", max: 60000, count: 0 },
      { label: "1–3m", max: 180000, count: 0 },
      { label: "3–5m", max: 300000, count: 0 },
      { label: "5m+", max: Infinity, count: 0 },
    ];
    for (const t of campaignTotals.allTasks) {
      if (t.duration_ms <= 0) continue;
      const b = buckets.find((b) => t.duration_ms < b.max);
      if (b) b.count++;
    }
    return buckets.map((b) => ({ range: b.label, tasks: b.count })).filter((b) => b.tasks > 0);
  }, [campaignTotals]);

  const campaignOutcomes = useMemo(() => {
    const reasonMap = new Map<string, number>();
    for (const t of campaignTotals.allTasks) {
      const reason = t.end_reason || t.status || "unknown";
      reasonMap.set(reason, (reasonMap.get(reason) || 0) + 1);
    }
    return Array.from(reasonMap.entries())
      .map(([name, value]) => ({ name, value }))
      .sort((a, b) => b.value - a.value);
  }, [campaignTotals]);

  const agentStatusCounts = useMemo(() => {
    if (allAgents.length === 0) return { total: 0, deployed: 0, draft: 0, paused: 0, archived: 0 };
    return {
      total: allAgents.length,
      deployed: allAgents.filter((a) => a.status === "deployed").length,
      draft: allAgents.filter((a) => a.status === "draft").length,
      paused: allAgents.filter((a) => a.status === "paused").length,
      archived: allAgents.filter((a) => a.status === "archived").length,
    };
  }, [allAgents]);

  const totals = useMemo(() => {
    let sessions = 0, activeSessions = 0, turns = 0, totalCost = 0;
    let latencySum = 0, latencyCount = 0, errorSum = 0, errorCount = 0;
    let totalTransfers = 0, totalRatings = 0, ratingSum = 0;
    agentAnalyticsMap.forEach((a) => {
      sessions += a.total_sessions;
      activeSessions += a.active_sessions;
      turns += a.total_turns;
      totalCost += a.cost_estimate.total_cost_usd;
      totalTransfers += a.transfers.total_transfers;
      if (a.avg_latency_ms > 0) { latencySum += a.avg_latency_ms; latencyCount++; }
      if (a.total_sessions > 0) { errorSum += a.error_rate; errorCount++; }
      if (a.feedback_summary.total_ratings > 0) {
        totalRatings += a.feedback_summary.total_ratings;
        ratingSum += a.feedback_summary.avg_rating * a.feedback_summary.total_ratings;
      }
    });
    return {
      sessions, activeSessions, turns, totalCost, totalTransfers,
      avgLatency: latencyCount > 0 ? Math.round(latencySum / latencyCount) : 0,
      avgErrorRate: errorCount > 0 ? (errorSum / errorCount) : 0,
      avgRating: totalRatings > 0 ? ratingSum / totalRatings : 0,
      totalRatings,
    };
  }, [agentAnalyticsMap]);

  const statusPie = useMemo(() => {
    return [
      { name: "Deployed", value: agentStatusCounts.deployed },
      { name: "Draft", value: agentStatusCounts.draft },
      { name: "Paused", value: agentStatusCounts.paused },
      { name: "Archived", value: agentStatusCounts.archived },
    ].filter((d) => d.value > 0);
  }, [agentStatusCounts]);

  const sessionsByAgent = useMemo(() => {
    const data: { name: string; sessions: number; errors: number }[] = [];
    deployedAgents.forEach((agent) => {
      const a = agentAnalyticsMap.get(agent.agent_id);
      if (a && a.total_sessions > 0) {
        data.push({
          name: agent.name.length > 15 ? agent.name.slice(0, 15) + "…" : agent.name,
          sessions: a.total_sessions,
          errors: Math.round(a.total_sessions * a.error_rate / 100),
        });
      }
    });
    return data.sort((a, b) => b.sessions - a.sessions).slice(0, 10);
  }, [deployedAgents, agentAnalyticsMap]);

  const costByAgent = useMemo(() => {
    const data: { name: string; llm: number; tts: number; stt: number }[] = [];
    deployedAgents.forEach((agent) => {
      const a = agentAnalyticsMap.get(agent.agent_id);
      if (a && a.cost_estimate.total_cost_usd > 0) {
        data.push({
          name: agent.name.length > 15 ? agent.name.slice(0, 15) + "…" : agent.name,
          llm: Math.round(a.cost_estimate.llm_cost_usd * 100) / 100,
          tts: Math.round(a.cost_estimate.tts_cost_usd * 100) / 100,
          stt: Math.round(a.cost_estimate.stt_cost_usd * 100) / 100,
        });
      }
    });
    return data.sort((a, b) => (b.llm + b.tts + b.stt) - (a.llm + a.tts + a.stt)).slice(0, 10);
  }, [deployedAgents, agentAnalyticsMap]);

  const latencyByAgent = useMemo(() => {
    const data: { name: string; latency: number }[] = [];
    deployedAgents.forEach((agent) => {
      const a = agentAnalyticsMap.get(agent.agent_id);
      if (a && a.avg_latency_ms > 0) {
        data.push({
          name: agent.name.length > 15 ? agent.name.slice(0, 15) + "…" : agent.name,
          latency: Math.round(a.avg_latency_ms),
        });
      }
    });
    return data.sort((a, b) => b.latency - a.latency).slice(0, 10);
  }, [deployedAgents, agentAnalyticsMap]);

  const allSessionsByDay = useMemo(() => {
    const dayMap = new Map<string, number>();
    agentAnalyticsMap.forEach((a) => {
      for (const d of a.sessions_by_day) {
        dayMap.set(d.day, (dayMap.get(d.day) || 0) + d.count);
      }
    });
    return Array.from(dayMap.entries())
      .map(([day, count]) => ({ day, count }))
      .sort((a, b) => a.day.localeCompare(b.day))
      .slice(-14);
  }, [agentAnalyticsMap]);

  const outcomeAgg = useMemo(() => {
    const outcomeMap = new Map<string, number>();
    agentAnalyticsMap.forEach((a) => {
      for (const o of a.call_outcomes) {
        outcomeMap.set(o.end_reason, (outcomeMap.get(o.end_reason) || 0) + o.count);
      }
    });
    return Array.from(outcomeMap.entries())
      .map(([name, value]) => ({ name, value }))
      .sort((a, b) => b.value - a.value);
  }, [agentAnalyticsMap]);

  const toolUsageAgg = useMemo(() => {
    const toolMap = new Map<string, { calls: number; successSum: number; latencySum: number; count: number }>();
    agentAnalyticsMap.forEach((a) => {
      for (const t of a.tool_usage) {
        const prev = toolMap.get(t.tool_name) || { calls: 0, successSum: 0, latencySum: 0, count: 0 };
        prev.calls += t.call_count;
        prev.successSum += t.success_rate;
        prev.latencySum += t.avg_latency_ms;
        prev.count++;
        toolMap.set(t.tool_name, prev);
      }
    });
    return Array.from(toolMap.entries()).map(([name, v]) => ({
      name,
      calls: v.calls,
      successRate: v.count > 0 ? Math.round(v.successSum / v.count * 10) / 10 : 0,
      avgLatency: v.count > 0 ? Math.round(v.latencySum / v.count) : 0,
    })).sort((a, b) => b.calls - a.calls);
  }, [agentAnalyticsMap]);

  if (agentsLoading || analyticsLoading) return <Skeleton className="h-60 w-full" />;

  return (
    <div className="space-y-4">
      {/* KPI Cards */}
      <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-4">
        <StatCard icon={Bot} label="AI Agents" value={String(agentStatusCounts.total)} sub={`${agentStatusCounts.deployed} deployed`} />
        <StatCard icon={Activity} label="Sessions" value={String(totals.sessions)} sub={totals.activeSessions > 0 ? `${totals.activeSessions} active` : undefined} />
        <StatCard icon={Zap} label="Avg Latency" value={totals.avgLatency > 0 ? `${totals.avgLatency}ms` : "—"} />
        <StatCard icon={AlertCircle} label="Error Rate" value={`${totals.avgErrorRate.toFixed(1)}%`} warn={totals.avgErrorRate > 5} />
        <StatCard icon={Phone} label="Total Turns" value={fmtNumber(totals.turns)} />
        <StatCard icon={PhoneForwarded} label="Transfers" value={String(totals.totalTransfers)} />
        <StatCard icon={DollarSign} label="Total Cost" value={totals.totalCost > 0 ? `$${totals.totalCost.toFixed(2)}` : "—"} />
        <StatCard icon={Star} label="Avg Rating" value={totals.avgRating > 0 ? `${totals.avgRating.toFixed(1)}/5` : "—"} sub={totals.totalRatings > 0 ? `${totals.totalRatings} ratings` : undefined} />
      </div>

      {/* Row 1: Agent Status Pie + Sessions by Day */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {statusPie.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Agent Status Distribution</CardTitle></CardHeader>
            <CardContent className="flex justify-center">
              <ResponsiveContainer width="100%" height={250}>
                <PieChart>
                  <Pie data={statusPie} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80} label>
                    {statusPie.map((_, i) => (
                      <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}

        {allSessionsByDay.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Sessions by Day</CardTitle></CardHeader>
            <CardContent>
              <ResponsiveContainer width="100%" height={250}>
                <AreaChart data={allSessionsByDay}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="day" tick={{ fontSize: 10 }} angle={-30} textAnchor="end" height={50} />
                  <YAxis allowDecimals={false} />
                  <Tooltip />
                  <Area type="monotone" dataKey="count" name="Sessions" stroke="#6366f1" fill="#6366f1" fillOpacity={0.2} />
                </AreaChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
      </div>

      {/* Row 2: Sessions by Agent + Cost by Agent */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {sessionsByAgent.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Sessions by Agent</CardTitle></CardHeader>
            <CardContent>
              <ResponsiveContainer width="100%" height={250}>
                <BarChart data={sessionsByAgent} layout="vertical">
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis type="number" allowDecimals={false} />
                  <YAxis type="category" dataKey="name" width={110} tick={{ fontSize: 11 }} />
                  <Tooltip />
                  <Legend />
                  <Bar dataKey="sessions" name="Sessions" fill="#6366f1" stackId="a" />
                  <Bar dataKey="errors" name="Errors" fill="#ef4444" stackId="a" />
                </BarChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}

        {costByAgent.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Cost by Agent ($)</CardTitle></CardHeader>
            <CardContent>
              <ResponsiveContainer width="100%" height={250}>
                <BarChart data={costByAgent} layout="vertical">
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis type="number" />
                  <YAxis type="category" dataKey="name" width={110} tick={{ fontSize: 11 }} />
                  <Tooltip formatter={(v) => `$${v}`} />
                  <Legend />
                  <Bar dataKey="llm" name="LLM" fill="#6366f1" stackId="a" />
                  <Bar dataKey="tts" name="TTS" fill="#22c55e" stackId="a" />
                  <Bar dataKey="stt" name="STT" fill="#f59e0b" stackId="a" />
                </BarChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
      </div>

      {/* Row 3: Latency by Agent + Call Outcomes */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {latencyByAgent.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Avg Latency by Agent (ms)</CardTitle></CardHeader>
            <CardContent>
              <ResponsiveContainer width="100%" height={250}>
                <BarChart data={latencyByAgent}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="name" tick={{ fontSize: 10 }} angle={-30} textAnchor="end" height={60} />
                  <YAxis />
                  <Tooltip formatter={(v) => `${v}ms`} />
                  <Bar dataKey="latency" name="Latency" fill="#8b5cf6" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}

        {outcomeAgg.length > 0 && (
          <Card>
            <CardHeader><CardTitle className="text-sm">Call Outcomes (All Agents)</CardTitle></CardHeader>
            <CardContent className="flex justify-center">
              <ResponsiveContainer width="100%" height={250}>
                <PieChart>
                  <Pie data={outcomeAgg} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80} label>
                    {outcomeAgg.map((_, i) => (
                      <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        )}
      </div>

      {/* Tool Usage Table */}
      {toolUsageAgg.length > 0 && (
        <Card>
          <CardHeader><CardTitle className="text-sm">Tool Usage (All Agents)</CardTitle></CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Tool</TableHead>
                  <TableHead className="text-right">Invocations</TableHead>
                  <TableHead className="text-right">Success Rate</TableHead>
                  <TableHead className="text-right">Avg Latency</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {toolUsageAgg.map((t) => (
                  <TableRow key={t.name}>
                    <TableCell className="font-mono text-xs">{t.name}</TableCell>
                    <TableCell className="text-right">{t.calls}</TableCell>
                    <TableCell className="text-right">{t.successRate}%</TableCell>
                    <TableCell className="text-right">{t.avgLatency}ms</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      )}

      {/* ── Campaign Analytics ── */}
      {campaignTotals.totalTasks > 0 && (
        <>
          <h3 className="text-sm font-semibold text-muted-foreground pt-2">Campaign Analytics</h3>

          {/* Campaign KPI Cards */}
          <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-4">
            <StatCard icon={Activity} label="Campaigns" value={String(campaignMap.size)} sub={campaignTotals.activeCampaigns > 0 ? `${campaignTotals.activeCampaigns} running` : "none active"} />
            <StatCard icon={Phone} label="Total Tasks" value={String(campaignTotals.totalTasks)} />
            <StatCard icon={UserCheck} label="Completed" value={String(campaignTotals.completed)} />
            <StatCard icon={AlertCircle} label="Failed" value={String(campaignTotals.failed)} warn={campaignTotals.failed > 0} />
            <StatCard icon={Clock} label="In Progress" value={String(campaignTotals.inProgress)} />
            <StatCard icon={Clock} label="Avg Duration" value={campaignTotals.avgDurationMs > 0 ? fmtDuration(campaignTotals.avgDurationMs / 1000) : "—"} />
            <StatCard icon={AlertCircle} label="Error Rate" value={`${campaignTotals.errorRate}%`} warn={campaignTotals.errorRate > 10} />
          </div>

          {/* Campaign Charts Row 1: Status Pie + Tasks by Agent */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            {campaignStatusPie.length > 0 && (
              <Card>
                <CardHeader><CardTitle className="text-sm">Campaign Task Status</CardTitle></CardHeader>
                <CardContent className="flex justify-center">
                  <ResponsiveContainer width="100%" height={250}>
                    <PieChart>
                      <Pie data={campaignStatusPie} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80} label>
                        {campaignStatusPie.map((entry) => (
                          <Cell key={entry.name} fill={entry.name === "Completed" ? "#22c55e" : entry.name === "Failed" ? "#ef4444" : "#f59e0b"} />
                        ))}
                      </Pie>
                      <Tooltip />
                      <Legend />
                    </PieChart>
                  </ResponsiveContainer>
                </CardContent>
              </Card>
            )}

            {campaignByAgent.length > 0 && (
              <Card>
                <CardHeader><CardTitle className="text-sm">Campaign Tasks by Agent</CardTitle></CardHeader>
                <CardContent>
                  <ResponsiveContainer width="100%" height={250}>
                    <BarChart data={campaignByAgent} layout="vertical">
                      <CartesianGrid strokeDasharray="3 3" />
                      <XAxis type="number" allowDecimals={false} />
                      <YAxis type="category" dataKey="name" width={110} tick={{ fontSize: 11 }} />
                      <Tooltip />
                      <Legend />
                      <Bar dataKey="completed" name="Completed" fill="#22c55e" stackId="a" />
                      <Bar dataKey="failed" name="Failed" fill="#ef4444" stackId="a" />
                      <Bar dataKey="inProgress" name="In Progress" fill="#f59e0b" stackId="a" />
                    </BarChart>
                  </ResponsiveContainer>
                </CardContent>
              </Card>
            )}
          </div>

          {/* Campaign Charts Row 2: Duration Distribution + Outcomes */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            {campaignDurationDist.length > 0 && (
              <Card>
                <CardHeader><CardTitle className="text-sm">Campaign Task Duration Distribution</CardTitle></CardHeader>
                <CardContent>
                  <ResponsiveContainer width="100%" height={250}>
                    <BarChart data={campaignDurationDist}>
                      <CartesianGrid strokeDasharray="3 3" />
                      <XAxis dataKey="range" tick={{ fontSize: 11 }} />
                      <YAxis allowDecimals={false} />
                      <Tooltip />
                      <Bar dataKey="tasks" name="Tasks" fill="#8b5cf6" radius={[4, 4, 0, 0]} />
                    </BarChart>
                  </ResponsiveContainer>
                </CardContent>
              </Card>
            )}

            {campaignOutcomes.length > 0 && (
              <Card>
                <CardHeader><CardTitle className="text-sm">Campaign End Reasons</CardTitle></CardHeader>
                <CardContent className="flex justify-center">
                  <ResponsiveContainer width="100%" height={250}>
                    <PieChart>
                      <Pie data={campaignOutcomes} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80} label>
                        {campaignOutcomes.map((_, i) => (
                          <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                        ))}
                      </Pie>
                      <Tooltip />
                      <Legend />
                    </PieChart>
                  </ResponsiveContainer>
                </CardContent>
              </Card>
            )}
          </div>

          {/* Recent Campaign Tasks Table */}
          {campaignTotals.allTasks.length > 0 && (
            <Card>
              <CardHeader><CardTitle className="text-sm">Recent Campaign Tasks (Last 15)</CardTitle></CardHeader>
              <CardContent>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Agent</TableHead>
                      <TableHead>Prospect</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead className="text-right">Duration</TableHead>
                      <TableHead className="text-right">Turns</TableHead>
                      <TableHead>End Reason</TableHead>
                      <TableHead>Date</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {campaignTotals.allTasks
                      .sort((a, b) => new Date(b.started_at).getTime() - new Date(a.started_at).getTime())
                      .slice(0, 15)
                      .map((t, i) => (
                        <TableRow key={`${t.session_id ?? i}`}>
                          <TableCell className="text-xs font-medium">{t.agentName}</TableCell>
                          <TableCell className="text-xs">{t.prospect_name || t.prospect_phone || t.phone_number || "—"}</TableCell>
                          <TableCell>
                            <Badge
                              variant={t.status === "completed" ? "default" : t.status === "failed" ? "destructive" : "secondary"}
                              className="text-xs"
                            >
                              {t.status}
                            </Badge>
                          </TableCell>
                          <TableCell className="text-right text-xs">{t.duration_ms > 0 ? fmtDuration(t.duration_ms / 1000) : "—"}</TableCell>
                          <TableCell className="text-right text-xs">{t.turn_count ?? "—"}</TableCell>
                          <TableCell className="text-xs">{t.end_reason || "—"}</TableCell>
                          <TableCell className="text-xs text-muted-foreground">
                            {t.started_at ? new Date(t.started_at).toLocaleString() : "—"}
                          </TableCell>
                        </TableRow>
                      ))}
                  </TableBody>
                </Table>
              </CardContent>
            </Card>
          )}
        </>
      )}

      {/* Agent Leaderboard */}
      <Card>
        <CardHeader><CardTitle className="text-sm">AI Agent Leaderboard</CardTitle></CardHeader>
        <CardContent>
          {allAgents.length === 0 ? (
            <p className="text-muted-foreground text-sm py-8 text-center">No AI agents found.</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Agent</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Sessions</TableHead>
                  <TableHead className="text-right">Turns</TableHead>
                  <TableHead className="text-right">Avg Latency</TableHead>
                  <TableHead className="text-right">Error Rate</TableHead>
                  <TableHead className="text-right">Transfers</TableHead>
                  <TableHead className="text-right">Cost</TableHead>
                  <TableHead className="text-right">Rating</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {allAgents
                  .sort((a, b) => {
                    const aA = agentAnalyticsMap.get(a.agent_id);
                    const bA = agentAnalyticsMap.get(b.agent_id);
                    return (bA?.total_sessions ?? 0) - (aA?.total_sessions ?? 0);
                  })
                  .map((agent) => {
                    const a = agentAnalyticsMap.get(agent.agent_id);
                    return (
                      <TableRow key={agent.agent_id} className="cursor-pointer hover:bg-muted/50" onClick={() => router.push(`/agents/${agent.agent_id}/analytics`)}>
                        <TableCell className="font-medium">
                          <Link href={`/agents/${agent.agent_id}/analytics`} className="text-primary underline underline-offset-2 hover:text-primary/80" onClick={(e) => e.stopPropagation()}>
                            {agent.name}
                          </Link>
                        </TableCell>
                        <TableCell>
                          <Badge
                            variant={agent.status === "deployed" ? "default" : agent.status === "paused" ? "secondary" : "outline"}
                            className="text-xs"
                          >
                            {agent.status}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-right">{a?.total_sessions ?? 0}</TableCell>
                        <TableCell className="text-right">{a?.total_turns ?? 0}</TableCell>
                        <TableCell className="text-right text-xs">
                          {a?.avg_latency_ms ? `${Math.round(a.avg_latency_ms)}ms` : "—"}
                        </TableCell>
                        <TableCell className="text-right">
                          <span className={cn("text-xs", a?.error_rate && a.error_rate > 5 && "text-destructive font-medium")}>
                            {a?.error_rate != null ? `${a.error_rate.toFixed(1)}%` : "—"}
                          </span>
                        </TableCell>
                        <TableCell className="text-right text-xs">{a?.transfers.total_transfers ?? 0}</TableCell>
                        <TableCell className="text-right text-xs">
                          {a?.cost_estimate.total_cost_usd ? `$${a.cost_estimate.total_cost_usd.toFixed(2)}` : "—"}
                        </TableCell>
                        <TableCell className="text-right">
                          {a?.feedback_summary.total_ratings ? (
                            <span className={cn("text-xs font-medium", a.feedback_summary.avg_rating >= 3.5 ? "text-green-600" : "text-amber-600")}>
                              {a.feedback_summary.avg_rating.toFixed(1)}/5
                            </span>
                          ) : (
                            <span className="text-xs text-muted-foreground">—</span>
                          )}
                        </TableCell>
                      </TableRow>
                    );
                  })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

/* ── Main Page ── */

export default function AnalyticsPage() {
  const [from, setFrom] = useState(defaultFrom);
  const [to, setTo] = useState(defaultTo);

  const quota = useQuotaStatus();
  const { data: calls } = useCallHistory();
  const { data: agents } = useAgentDirectory();
  const { data: perf } = useAgentPerformance();

  const quotaResources = quota.data?.resources ?? [];
  const sttQuota = getQuota(quotaResources, "stt_minutes");
  const streamingQuota = getQuota(quotaResources, "streaming_minutes");
  const ttsQuota = getQuota(quotaResources, "tts_characters");
  const apiQuota = getQuota(quotaResources, "api_calls");

  const callStats = useMemo(() => {
    if (!calls || calls.length === 0) return { total: 0, avgDuration: 0 };
    const total = calls.length;
    const avgDuration = calls.reduce((sum, c) => sum + (c.duration || 0), 0) / total;
    return { total, avgDuration };
  }, [calls]);

  const agentStats = useMemo(() => {
    if (!agents) return { total: 0, available: 0, onCall: 0 };
    return {
      total: agents.length,
      available: agents.filter((a) => a.status === "Available").length,
      onCall: agents.filter((a) => a.status === "On Call").length,
    };
  }, [agents]);

  const perfTotals = useMemo(() => {
    if (!perf || perf.length === 0) return { totalTalkMin: 0, positivePct: 0 };
    const totalCalls = perf.reduce((s, a) => s + a.totalCalls, 0);
    const totalPos = perf.reduce((s, a) => s + a.sentimentPositive, 0);
    const totalTalkMin = perf.reduce((s, a) => s + a.totalTalkMin, 0);
    return { totalTalkMin, positivePct: totalCalls > 0 ? Math.round((totalPos / totalCalls) * 100) : 0 };
  }, [perf]);

  return (
    <div className="space-y-6">
      <div className="flex justify-end gap-3">
        <div className="space-y-1">
          <Label htmlFor="from" className="text-xs">From</Label>
          <Input id="from" type="date" value={from} onChange={(e) => setFrom(e.target.value)} className="w-36 h-8 text-xs" />
        </div>
        <div className="space-y-1">
          <Label htmlFor="to" className="text-xs">To</Label>
          <Input id="to" type="date" value={to} onChange={(e) => setTo(e.target.value)} className="w-36 h-8 text-xs" />
        </div>
      </div>

      {quota.isLoading ? (
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-4">
          {Array.from({ length: 8 }).map((_, i) => (
            <Card key={i}>
              <CardHeader className="pb-2"><Skeleton className="h-4 w-20" /></CardHeader>
              <CardContent><Skeleton className="h-8 w-12" /></CardContent>
            </Card>
          ))}
        </div>
      ) : (
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-4">
          <StatCard icon={Phone} label="Total Calls" value={String(callStats.total)} sub={callStats.total > 0 ? `avg ${fmtDuration(callStats.avgDuration)}` : undefined} />
          <StatCard icon={Users} label="Agents" value={String(agentStats.total)} sub={`${agentStats.available} available`} />
          <StatCard icon={PhoneCall} label="On Call" value={String(agentStats.onCall)} sub={`${perfTotals.totalTalkMin}m total talk`} />
          <StatCard icon={UserCheck} label="Sentiment" value={`${perfTotals.positivePct}%`} sub="positive calls" />
          <StatCard icon={Radio} label="Streaming" value={streamingQuota ? `${streamingQuota.used.toFixed(1)}` : "—"} sub={streamingQuota ? `of ${streamingQuota.limit} min` : "min"} />
          <StatCard icon={Mic} label="STT Usage" value={sttQuota ? `${sttQuota.used.toFixed(1)}` : "—"} sub={sttQuota ? `of ${sttQuota.limit} min` : "min"} />
          <StatCard icon={Volume2} label="TTS Usage" value={ttsQuota ? fmtNumber(ttsQuota.used) : "—"} sub={ttsQuota ? `of ${fmtNumber(ttsQuota.limit)} chars` : undefined} />
          <StatCard icon={Zap} label="API Calls" value={apiQuota ? fmtNumber(apiQuota.used) : "—"} sub={apiQuota ? `of ${fmtNumber(apiQuota.limit)}` : undefined} />
        </div>
      )}

      <Tabs defaultValue="calls">
        <TabsList>
          <TabsTrigger value="calls">Calls</TabsTrigger>
          <TabsTrigger value="agents">Agents</TabsTrigger>
          <TabsTrigger value="ai-agents">AI Agents</TabsTrigger>
          <TabsTrigger value="stt">STT & Streaming</TabsTrigger>
          <TabsTrigger value="tts">TTS</TabsTrigger>
          <TabsTrigger value="usage">Usage</TabsTrigger>
        </TabsList>
        <TabsContent value="calls">
          <CallsTab />
        </TabsContent>
        <TabsContent value="agents">
          <AgentsTab />
        </TabsContent>
        <TabsContent value="ai-agents">
          <AIAgentsTab from={from} to={to} />
        </TabsContent>
        <TabsContent value="stt">
          <SttStreamingTab from={from} to={to} quotaResources={quotaResources} />
        </TabsContent>
        <TabsContent value="tts">
          <TtsTab from={from} to={to} quotaResources={quotaResources} />
        </TabsContent>
        <TabsContent value="usage">
          <UsageTab from={from} to={to} quotaResources={quotaResources} />
        </TabsContent>
      </Tabs>
    </div>
  );
}
