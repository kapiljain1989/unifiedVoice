"use client";

import { use, useMemo } from "react";
import Link from "next/link";
import {
  ArrowLeft,
  Phone,
  UserCheck,
  AlertCircle,
  Clock,
  Zap,
  Star,
  PhoneCall,
} from "lucide-react";
import {
  BarChart,
  Bar,
  PieChart,
  Pie,
  Cell,
  LineChart,
  Line,
  AreaChart,
  Area,
  RadarChart,
  Radar,
  PolarGrid,
  PolarAngleAxis,
  PolarRadiusAxis,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from "recharts";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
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
import { cn } from "@/lib/utils";
import { useAgentMemberDetail } from "@/hooks/use-console";

const SENTIMENT_COLORS = { positive: "#22c55e", neutral: "#94a3b8", negative: "#ef4444" };
const PIE_COLORS = ["#6366f1", "#22c55e", "#f59e0b", "#ef4444", "#8b5cf6", "#06b6d4"];

const STATUS_BADGE_VARIANT: Record<string, "default" | "outline" | "secondary" | "destructive"> = {
  Available: "default",
  Busy: "destructive",
  "On Break": "secondary",
  "Wrap-up": "outline",
  "On Call": "default",
};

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

function fmtDuration(s: number) {
  if (s <= 0) return "—";
  if (s >= 3600) return `${Math.floor(s / 3600)}h ${Math.round((s % 3600) / 60)}m`;
  if (s >= 60) return `${Math.floor(s / 60)}m ${Math.round(s % 60)}s`;
  return `${Math.round(s)}s`;
}

function pct(num: number, den: number) {
  if (den === 0) return 0;
  return Math.round((num / den) * 100);
}

export default function MemberDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const { data: detail, isLoading } = useAgentMemberDetail(id);

  const sentimentPie = useMemo(() => {
    if (!detail) return [];
    const s = detail.stats;
    return [
      { name: "Positive", value: s.sentimentPositive },
      { name: "Neutral", value: s.sentimentNeutral },
      { name: "Negative", value: s.sentimentNegative },
    ].filter((d) => d.value > 0);
  }, [detail]);

  const outcomeData = useMemo(() => {
    if (!detail) return [];
    return [
      { name: "Completed", value: detail.stats.completedCalls },
      { name: "Failed", value: detail.stats.failedCalls },
    ].filter((d) => d.value > 0);
  }, [detail]);

  const radarData = useMemo(() => {
    if (!detail) return [];
    const s = detail.stats;
    const successRate = s.totalCalls > 0 ? (s.completedCalls / s.totalCalls) * 100 : 0;
    const positiveRate = s.totalCalls > 0 ? (s.sentimentPositive / s.totalCalls) * 100 : 0;
    const satisfaction = (s.avgSatisfaction ?? 0) * 20;
    const efficiency = s.avgDurationSec > 0 ? Math.min(100, (300 / s.avgDurationSec) * 100) : 0;
    const volume = Math.min(100, (s.totalCalls / 50) * 100);
    return [
      { metric: "Success Rate", value: Math.round(successRate) },
      { metric: "Satisfaction", value: Math.round(satisfaction) },
      { metric: "Positive Sentiment", value: Math.round(positiveRate) },
      { metric: "Efficiency", value: Math.round(efficiency) },
      { metric: "Call Volume", value: Math.round(volume) },
    ];
  }, [detail]);

  const callDurationData = useMemo(() => {
    if (!detail || detail.calls.length === 0) return [];
    return detail.calls
      .filter((c) => c.startTime)
      .sort((a, b) => new Date(a.startTime).getTime() - new Date(b.startTime).getTime())
      .map((c) => ({
        date: new Date(c.startTime).toLocaleDateString("en-US", { month: "short", day: "numeric" }),
        duration: Math.round((c.duration || 0) / 60 * 10) / 10,
        sentiment: c.sentiment === "positive" ? 1 : c.sentiment === "negative" ? -1 : 0,
      }));
  }, [detail]);

  const sentimentTrend = useMemo(() => {
    if (!detail || detail.calls.length === 0) return [];
    const sorted = detail.calls
      .filter((c) => c.startTime)
      .sort((a, b) => new Date(a.startTime).getTime() - new Date(b.startTime).getTime());
    let pos = 0, neu = 0, neg = 0;
    return sorted.map((c) => {
      if (c.sentiment === "positive") pos++;
      else if (c.sentiment === "negative") neg++;
      else neu++;
      const total = pos + neu + neg;
      return {
        date: new Date(c.startTime).toLocaleDateString("en-US", { month: "short", day: "numeric" }),
        positive: Math.round((pos / total) * 100),
        negative: Math.round((neg / total) * 100),
      };
    });
  }, [detail]);

  if (isLoading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-64" />
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
          {Array.from({ length: 8 }).map((_, i) => (
            <Card key={i}>
              <CardHeader className="pb-2"><Skeleton className="h-4 w-24" /></CardHeader>
              <CardContent><Skeleton className="h-8 w-16" /></CardContent>
            </Card>
          ))}
        </div>
      </div>
    );
  }

  if (!detail) {
    return (
      <div className="space-y-6">
        <Button variant="ghost" size="icon-xs" nativeButton={false} render={<Link href="/analytics" />}>
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <p className="text-muted-foreground text-sm text-center py-12">Agent not found.</p>
      </div>
    );
  }

  const { agent, stats, calls } = detail;
  const successRate = pct(stats.completedCalls, stats.totalCalls);
  const positiveRate = pct(stats.sentimentPositive, stats.totalCalls);

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center gap-3">
        <Button variant="ghost" size="icon-xs" nativeButton={false} render={<Link href="/analytics" />}>
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <h1 className="text-xl font-bold">{agent.name}</h1>
        <Badge variant={STATUS_BADGE_VARIANT[agent.status] ?? "outline"} className="text-xs">
          {agent.status}
        </Badge>
        {agent.department && (
          <span className="text-sm text-muted-foreground">{agent.department}</span>
        )}
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-4">
        <StatCard icon={Phone} label="Total Calls" value={String(stats.totalCalls)} />
        <StatCard icon={UserCheck} label="Completed" value={String(stats.completedCalls)} />
        <StatCard icon={AlertCircle} label="Failed" value={String(stats.failedCalls)} warn={stats.failedCalls > 0} />
        <StatCard icon={Clock} label="Avg Handle" value={fmtDuration(stats.avgDurationSec)} />
        <StatCard icon={Clock} label="Talk Time" value={`${stats.totalTalkMin}m`} />
        <StatCard icon={Zap} label="Success Rate" value={`${successRate}%`} />
        <StatCard
          icon={Star}
          label="Satisfaction"
          value={stats.avgSatisfaction != null ? `${stats.avgSatisfaction.toFixed(1)}/5` : "—"}
        />
        <StatCard
          icon={PhoneCall}
          label="Positive %"
          value={`${positiveRate}%`}
          sub={`${stats.sentimentPositive} positive`}
        />
      </div>

      {/* Tabs */}
      <Tabs defaultValue="overview">
        <TabsList>
          <TabsTrigger value="overview">Overview</TabsTrigger>
          <TabsTrigger value="calls">Call History</TabsTrigger>
        </TabsList>

        {/* Overview Tab — all charts */}
        <TabsContent value="overview">
          <div className="space-y-4">
            {/* Row 1: Sentiment Pie + Radar */}
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
              <Card>
                <CardHeader><CardTitle className="text-sm">Sentiment Distribution</CardTitle></CardHeader>
                <CardContent className="flex justify-center">
                  {sentimentPie.length > 0 ? (
                    <ResponsiveContainer width="100%" height={250}>
                      <PieChart>
                        <Pie data={sentimentPie} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80} label>
                          {sentimentPie.map((entry) => (
                            <Cell key={entry.name} fill={SENTIMENT_COLORS[entry.name.toLowerCase() as keyof typeof SENTIMENT_COLORS]} />
                          ))}
                        </Pie>
                        <Tooltip />
                        <Legend />
                      </PieChart>
                    </ResponsiveContainer>
                  ) : (
                    <p className="text-muted-foreground text-sm py-12">No sentiment data</p>
                  )}
                </CardContent>
              </Card>

              <Card>
                <CardHeader><CardTitle className="text-sm">Performance Radar</CardTitle></CardHeader>
                <CardContent className="flex justify-center">
                  {radarData.length > 0 ? (
                    <ResponsiveContainer width="100%" height={250}>
                      <RadarChart data={radarData}>
                        <PolarGrid />
                        <PolarAngleAxis dataKey="metric" tick={{ fontSize: 11 }} />
                        <PolarRadiusAxis angle={90} domain={[0, 100]} tick={false} />
                        <Radar dataKey="value" stroke="#6366f1" fill="#6366f1" fillOpacity={0.3} />
                        <Tooltip formatter={(v) => `${v}%`} />
                      </RadarChart>
                    </ResponsiveContainer>
                  ) : (
                    <p className="text-muted-foreground text-sm py-12">No performance data</p>
                  )}
                </CardContent>
              </Card>
            </div>

            {/* Row 2: Call Outcomes + Call Duration Trend */}
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
              <Card>
                <CardHeader><CardTitle className="text-sm">Call Outcomes</CardTitle></CardHeader>
                <CardContent className="flex justify-center">
                  {outcomeData.length > 0 ? (
                    <ResponsiveContainer width="100%" height={250}>
                      <BarChart data={outcomeData}>
                        <CartesianGrid strokeDasharray="3 3" />
                        <XAxis dataKey="name" />
                        <YAxis allowDecimals={false} />
                        <Tooltip />
                        <Bar dataKey="value" name="Calls" radius={[4, 4, 0, 0]}>
                          {outcomeData.map((entry) => (
                            <Cell key={entry.name} fill={entry.name === "Completed" ? "#22c55e" : "#ef4444"} />
                          ))}
                        </Bar>
                      </BarChart>
                    </ResponsiveContainer>
                  ) : (
                    <p className="text-muted-foreground text-sm py-12">No outcome data</p>
                  )}
                </CardContent>
              </Card>

              <Card>
                <CardHeader><CardTitle className="text-sm">Call Duration Trend (min)</CardTitle></CardHeader>
                <CardContent>
                  {callDurationData.length > 0 ? (
                    <ResponsiveContainer width="100%" height={250}>
                      <AreaChart data={callDurationData}>
                        <CartesianGrid strokeDasharray="3 3" />
                        <XAxis dataKey="date" tick={{ fontSize: 10 }} angle={-30} textAnchor="end" height={50} />
                        <YAxis allowDecimals={false} />
                        <Tooltip formatter={(v) => `${v} min`} />
                        <Area type="monotone" dataKey="duration" stroke="#6366f1" fill="#6366f1" fillOpacity={0.2} />
                      </AreaChart>
                    </ResponsiveContainer>
                  ) : (
                    <p className="text-muted-foreground text-sm py-12">No call data</p>
                  )}
                </CardContent>
              </Card>
            </div>

            {/* Row 3: Sentiment Trend */}
            {sentimentTrend.length > 1 && (
              <Card>
                <CardHeader><CardTitle className="text-sm">Sentiment Trend (cumulative %)</CardTitle></CardHeader>
                <CardContent>
                  <ResponsiveContainer width="100%" height={250}>
                    <LineChart data={sentimentTrend}>
                      <CartesianGrid strokeDasharray="3 3" />
                      <XAxis dataKey="date" tick={{ fontSize: 10 }} angle={-30} textAnchor="end" height={50} />
                      <YAxis domain={[0, 100]} />
                      <Tooltip formatter={(v) => `${v}%`} />
                      <Legend />
                      <Line type="monotone" dataKey="positive" name="Positive %" stroke="#22c55e" dot={false} />
                      <Line type="monotone" dataKey="negative" name="Negative %" stroke="#ef4444" dot={false} />
                    </LineChart>
                  </ResponsiveContainer>
                </CardContent>
              </Card>
            )}
          </div>
        </TabsContent>

        {/* Call History Tab */}
        <TabsContent value="calls">
          <Card>
            <CardHeader><CardTitle className="text-sm">Recent Calls ({calls.length})</CardTitle></CardHeader>
            <CardContent>
              {calls.length === 0 ? (
                <p className="text-muted-foreground text-sm py-8 text-center">No call history.</p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Caller</TableHead>
                      <TableHead>Dialed</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead className="text-right">Duration</TableHead>
                      <TableHead>Sentiment</TableHead>
                      <TableHead>Summary</TableHead>
                      <TableHead>Date</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {calls.map((c) => (
                      <TableRow key={c.id}>
                        <TableCell className="font-mono text-xs">{c.callerNumber || "—"}</TableCell>
                        <TableCell className="font-mono text-xs">{c.calledNumber || "—"}</TableCell>
                        <TableCell>
                          <Badge
                            variant={c.status === "completed" ? "default" : c.status === "failed" ? "destructive" : "outline"}
                            className="text-xs"
                          >
                            {c.status}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-right text-xs">{fmtDuration(c.duration || 0)}</TableCell>
                        <TableCell>
                          {c.sentiment ? (
                            <span className={cn(
                              "text-xs font-medium",
                              c.sentiment === "positive" && "text-green-600",
                              c.sentiment === "negative" && "text-red-600",
                              c.sentiment === "neutral" && "text-muted-foreground",
                            )}>
                              {c.sentiment}
                            </span>
                          ) : (
                            <span className="text-xs text-muted-foreground">—</span>
                          )}
                        </TableCell>
                        <TableCell className="text-xs max-w-[200px] truncate">{c.summary || "—"}</TableCell>
                        <TableCell className="text-xs text-muted-foreground">
                          {c.startTime ? new Date(c.startTime).toLocaleString() : "—"}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
