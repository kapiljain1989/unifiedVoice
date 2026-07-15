"use client";

import { use, useState } from "react";
import Link from "next/link";
import {
  ArrowLeft,
  Users,
  Clock,
  Zap,
  AlertCircle,
  PhoneForwarded,
  MessageSquare,
  Star,
  DollarSign,
} from "lucide-react";
import {
  BarChart,
  Bar,
  LineChart,
  Line,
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
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import { useAgent, useAgentAnalytics } from "@/hooks/use-agents";
import type { AgentAnalytics } from "@/lib/api/types";

const PIE_COLORS = ["#6366f1", "#22c55e", "#f59e0b", "#ef4444", "#8b5cf6", "#06b6d4", "#ec4899"];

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

function fmt(n: number, d = 1) {
  return n > 0 ? n.toFixed(d) : "0";
}

function fmtDuration(s: number) {
  if (s <= 0) return "—";
  if (s >= 60) return `${Math.floor(s / 60)}m ${Math.round(s % 60)}s`;
  return `${Math.round(s)}s`;
}

function fmtCost(usd: number) {
  if (usd < 0.01) return "<$0.01";
  return `$${usd.toFixed(2)}`;
}

function OverviewTab({ a }: { a: AgentAnalytics }) {
  return (
    <div className="space-y-4">
      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Sessions by Day</CardTitle>
        </CardHeader>
        <CardContent>
          {a.sessions_by_day.length > 0 ? (
            <ResponsiveContainer width="100%" height={280}>
              <BarChart data={a.sessions_by_day}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="day" tick={{ fontSize: 11 }} />
                <YAxis allowDecimals={false} />
                <Tooltip />
                <Bar dataKey="count" name="Sessions" fill="#6366f1" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          ) : (
            <p className="text-muted-foreground text-sm py-8 text-center">No session data.</p>
          )}
        </CardContent>
      </Card>

      {a.latency_trend.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Latency Trend</CardTitle>
          </CardHeader>
          <CardContent>
            <ResponsiveContainer width="100%" height={250}>
              <LineChart data={a.latency_trend}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="day" tick={{ fontSize: 11 }} />
                <YAxis yAxisId="left" />
                <YAxis yAxisId="right" orientation="right" />
                <Tooltip />
                <Legend />
                <Line yAxisId="left" type="monotone" dataKey="avg_latency_ms" name="Avg Latency (ms)" stroke="#6366f1" dot={false} />
                <Line yAxisId="right" type="monotone" dataKey="avg_response_len" name="Avg Response Len" stroke="#22c55e" dot={false} />
              </LineChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

function CostsTab({ a }: { a: AgentAnalytics }) {
  const c = a.cost_estimate;
  const data = [
    { name: "LLM", value: c.llm_cost_usd },
    { name: "TTS", value: c.tts_cost_usd },
    { name: "STT", value: c.stt_cost_usd },
  ].filter((d) => d.value > 0);

  return (
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Cost Breakdown</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-3">
            <div className="flex justify-between">
              <span className="text-sm text-muted-foreground">LLM (tokens)</span>
              <span className="text-sm font-medium">{fmtCost(c.llm_cost_usd)}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-sm text-muted-foreground">TTS (characters)</span>
              <span className="text-sm font-medium">{fmtCost(c.tts_cost_usd)}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-sm text-muted-foreground">STT (minutes)</span>
              <span className="text-sm font-medium">{fmtCost(c.stt_cost_usd)}</span>
            </div>
            <hr />
            <div className="flex justify-between">
              <span className="text-sm font-medium">Total</span>
              <span className="text-sm font-bold">{fmtCost(c.total_cost_usd)}</span>
            </div>
          </div>
        </CardContent>
      </Card>
      {data.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Cost Distribution</CardTitle>
          </CardHeader>
          <CardContent className="flex justify-center">
            <ResponsiveContainer width="100%" height={220}>
              <PieChart>
                <Pie data={data} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80} label>
                  {data.map((_, i) => (
                    <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip formatter={(v) => fmtCost(Number(v))} />
                <Legend />
              </PieChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

function TransfersTab({ a }: { a: AgentAnalytics }) {
  const t = a.transfers;
  return (
    <div className="space-y-4">
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard icon={PhoneForwarded} label="Total Transfers" value={String(t.total_transfers)} />
        <StatCard icon={Zap} label="Transfer Rate" value={`${fmt(t.transfer_rate)}%`} />
        <StatCard icon={PhoneForwarded} label="Blind" value={String(t.blind_transfers)} sub={`Attended: ${t.attended_transfers}`} />
        <StatCard icon={Users} label="To Human" value={`${fmt(t.transfer_to_human_rate)}%`} />
      </div>
      {t.top_destinations.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Top Destinations</CardTitle>
          </CardHeader>
          <CardContent>
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-muted-foreground">
                  <th className="py-1">Target</th>
                  <th className="py-1 text-right">Count</th>
                </tr>
              </thead>
              <tbody>
                {t.top_destinations.map((d) => (
                  <tr key={d.target} className="border-t">
                    <td className="py-1.5 font-mono text-xs">{d.target}</td>
                    <td className="py-1.5 text-right">{d.count}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

function ToolsTab({ a }: { a: AgentAnalytics }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-sm">Tool Usage</CardTitle>
      </CardHeader>
      <CardContent>
        {a.tool_usage.length > 0 ? (
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-muted-foreground">
                <th className="py-1">Tool</th>
                <th className="py-1 text-right">Calls</th>
                <th className="py-1 text-right">Success</th>
                <th className="py-1 text-right">Avg Latency</th>
              </tr>
            </thead>
            <tbody>
              {a.tool_usage.map((t) => (
                <tr key={t.tool_name} className="border-t">
                  <td className="py-1.5 font-mono text-xs">{t.tool_name}</td>
                  <td className="py-1.5 text-right">{t.call_count}</td>
                  <td className="py-1.5 text-right">{fmt(t.success_rate)}%</td>
                  <td className="py-1.5 text-right">{Math.round(t.avg_latency_ms)}ms</td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <p className="text-muted-foreground text-sm py-8 text-center">No tool usage data.</p>
        )}
      </CardContent>
    </Card>
  );
}

function OutcomesTab({ a }: { a: AgentAnalytics }) {
  return (
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
      {a.call_outcomes.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Call Outcomes</CardTitle>
          </CardHeader>
          <CardContent className="flex justify-center">
            <ResponsiveContainer width="100%" height={250}>
              <PieChart>
                <Pie data={a.call_outcomes} dataKey="count" nameKey="end_reason" cx="50%" cy="50%" outerRadius={80} label>
                  {a.call_outcomes.map((_, i) => (
                    <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip />
              </PieChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      )}
      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Outcome Breakdown</CardTitle>
        </CardHeader>
        <CardContent>
          {a.call_outcomes.length > 0 ? (
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-muted-foreground">
                  <th className="py-1">Reason</th>
                  <th className="py-1 text-right">Count</th>
                  <th className="py-1 text-right">%</th>
                </tr>
              </thead>
              <tbody>
                {a.call_outcomes.map((o) => (
                  <tr key={o.end_reason} className="border-t">
                    <td className="py-1.5">{o.end_reason}</td>
                    <td className="py-1.5 text-right">{o.count}</td>
                    <td className="py-1.5 text-right">{fmt(o.percent)}%</td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <p className="text-muted-foreground text-sm py-8 text-center">No outcome data.</p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

function FeedbackTab({ a }: { a: AgentAnalytics }) {
  const fb = a.feedback_summary;
  const ratingData = fb.rating_counts.map((count, i) => ({
    rating: `${i + 1} star`,
    count,
  }));

  return (
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div className="space-y-4">
        <div className="grid grid-cols-2 gap-4">
          <StatCard icon={Star} label="Avg Rating" value={fb.total_ratings > 0 ? fmt(fb.avg_rating) : "—"} sub={`${fb.total_ratings} ratings`} />
          <StatCard icon={Star} label="Satisfaction" value={fb.total_ratings > 0 ? `${fmt(fb.satisfaction_pct)}%` : "—"} sub="Rated 4 or 5" />
        </div>
      </div>
      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Rating Distribution</CardTitle>
        </CardHeader>
        <CardContent>
          {fb.total_ratings > 0 ? (
            <ResponsiveContainer width="100%" height={200}>
              <BarChart data={ratingData} layout="vertical">
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis type="number" allowDecimals={false} />
                <YAxis type="category" dataKey="rating" width={60} tick={{ fontSize: 12 }} />
                <Tooltip />
                <Bar dataKey="count" name="Ratings" fill="#f59e0b" radius={[0, 4, 4, 0]} />
              </BarChart>
            </ResponsiveContainer>
          ) : (
            <p className="text-muted-foreground text-sm py-8 text-center">No feedback collected yet.</p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

export default function AgentAnalyticsPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id: agentId } = use(params);
  const [from, setFrom] = useState(defaultFrom);
  const [to, setTo] = useState(defaultTo);
  const { data: agent } = useAgent(agentId);
  const { data: analytics, isLoading } = useAgentAnalytics(agentId, from, to);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <Button
            variant="ghost"
            size="icon-xs"
            nativeButton={false}
            render={<Link href={`/agents/${agentId}`} />}
          >
            <ArrowLeft className="h-4 w-4" />
          </Button>
          <h1 className="text-xl font-bold">
            {agent?.name ?? "Agent"} — Analytics
          </h1>
        </div>
        <div className="flex items-end gap-3">
          <div className="space-y-1">
            <Label htmlFor="from" className="text-xs">From</Label>
            <Input
              id="from"
              type="date"
              value={from}
              onChange={(e) => setFrom(e.target.value)}
              className="w-36 h-8 text-xs"
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="to" className="text-xs">To</Label>
            <Input
              id="to"
              type="date"
              value={to}
              onChange={(e) => setTo(e.target.value)}
              className="w-36 h-8 text-xs"
            />
          </div>
        </div>
      </div>

      {isLoading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {Array.from({ length: 8 }).map((_, i) => (
            <Card key={i}>
              <CardHeader className="pb-2"><Skeleton className="h-4 w-24" /></CardHeader>
              <CardContent><Skeleton className="h-8 w-16" /></CardContent>
            </Card>
          ))}
        </div>
      ) : analytics ? (
        <>
          <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-4">
            <StatCard icon={Users} label="Sessions" value={String(analytics.total_sessions)} sub={analytics.active_sessions > 0 ? `${analytics.active_sessions} active` : undefined} />
            <StatCard icon={Clock} label="Talk Time" value={`${fmt(analytics.talk_minutes.total_minutes, 0)}m`} sub={`avg ${fmt(analytics.talk_minutes.avg_minutes)}m`} />
            <StatCard icon={Clock} label="Avg Duration" value={fmtDuration(analytics.avg_duration_s)} sub={`${fmt(analytics.avg_turns_per_session)} turns/sess`} />
            <StatCard icon={Zap} label="Avg Latency" value={analytics.avg_latency_ms > 0 ? `${Math.round(analytics.avg_latency_ms)}ms` : "—"} />
            <StatCard icon={AlertCircle} label="Error Rate" value={`${fmt(analytics.error_rate)}%`} warn={analytics.error_rate > 5} />
            <StatCard icon={PhoneForwarded} label="Transfer Rate" value={`${fmt(analytics.transfers.transfer_rate)}%`} />
            <StatCard icon={MessageSquare} label="Barge-in" value={`${fmt(analytics.interruptions.barge_in_rate)}%`} />
            <StatCard icon={Star} label="Satisfaction" value={analytics.feedback_summary.total_ratings > 0 ? `${fmt(analytics.feedback_summary.avg_rating)}/5` : "—"} sub={analytics.feedback_summary.total_ratings > 0 ? `${fmt(analytics.feedback_summary.satisfaction_pct)}% satisfied` : undefined} />
          </div>

          <Tabs defaultValue="overview">
            <TabsList>
              <TabsTrigger value="overview">Overview</TabsTrigger>
              <TabsTrigger value="costs">Costs</TabsTrigger>
              <TabsTrigger value="transfers">Transfers</TabsTrigger>
              <TabsTrigger value="tools">Tools</TabsTrigger>
              <TabsTrigger value="outcomes">Outcomes</TabsTrigger>
              <TabsTrigger value="feedback">Feedback</TabsTrigger>
            </TabsList>
            <TabsContent value="overview"><OverviewTab a={analytics} /></TabsContent>
            <TabsContent value="costs"><CostsTab a={analytics} /></TabsContent>
            <TabsContent value="transfers"><TransfersTab a={analytics} /></TabsContent>
            <TabsContent value="tools"><ToolsTab a={analytics} /></TabsContent>
            <TabsContent value="outcomes"><OutcomesTab a={analytics} /></TabsContent>
            <TabsContent value="feedback"><FeedbackTab a={analytics} /></TabsContent>
          </Tabs>
        </>
      ) : (
        <div className="flex items-center justify-center py-12">
          <p className="text-muted-foreground text-sm">No analytics data available.</p>
        </div>
      )}
    </div>
  );
}
