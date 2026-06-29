"use client";

import { useState, useMemo } from "react";
import {
  useAnalyticsOverview,
  useDailyPipelineStats,
  useStepPerformance,
  useTopErrors,
} from "@/hooks/use-analytics";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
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
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from "recharts";

function defaultFrom() {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-01`;
}

function defaultTo() {
  const d = new Date();
  return d.toISOString().slice(0, 10);
}

export default function AnalyticsPage() {
  const [from, setFrom] = useState(defaultFrom);
  const [to, setTo] = useState(defaultTo);

  const overview = useAnalyticsOverview(from, to);
  const daily = useDailyPipelineStats(from, to);
  const steps = useStepPerformance(from, to);
  const errors = useTopErrors(from, to, 10);

  const chartData = useMemo(() => {
    if (!daily.data) return [];
    const byDay = new Map<string, { day: string; completed_jobs: number; failed_jobs: number; cancelled_jobs: number }>();
    for (const row of daily.data) {
      const existing = byDay.get(row.day);
      if (existing) {
        existing.completed_jobs += row.completed_jobs;
        existing.failed_jobs += row.failed_jobs;
        existing.cancelled_jobs += row.cancelled_jobs;
      } else {
        byDay.set(row.day, {
          day: row.day,
          completed_jobs: row.completed_jobs,
          failed_jobs: row.failed_jobs,
          cancelled_jobs: row.cancelled_jobs,
        });
      }
    }
    return Array.from(byDay.values()).sort((a, b) => a.day.localeCompare(b.day));
  }, [daily.data]);

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4">
        <h1 className="text-2xl font-bold">Analytics</h1>
        <div className="flex items-end gap-3">
          <div className="space-y-1">
            <Label htmlFor="from">From</Label>
            <Input
              id="from"
              type="date"
              value={from}
              onChange={(e) => setFrom(e.target.value)}
              className="w-40"
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="to">To</Label>
            <Input
              id="to"
              type="date"
              value={to}
              onChange={(e) => setTo(e.target.value)}
              className="w-40"
            />
          </div>
        </div>
      </div>

      {/* Overview cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {overview.isLoading ? (
          Array.from({ length: 4 }).map((_, i) => (
            <Card key={i}>
              <CardHeader className="pb-2">
                <Skeleton className="h-4 w-24" />
              </CardHeader>
              <CardContent>
                <Skeleton className="h-8 w-16" />
              </CardContent>
            </Card>
          ))
        ) : overview.data ? (
          <>
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm font-medium text-muted-foreground">Total Jobs</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-2xl font-bold">{overview.data.total_jobs}</p>
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm font-medium text-muted-foreground">Success Rate</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-2xl font-bold">{overview.data.success_rate}%</p>
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm font-medium text-muted-foreground">Avg Duration</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-2xl font-bold">
                  {overview.data.avg_duration_ms > 0
                    ? `${(overview.data.avg_duration_ms / 1000).toFixed(1)}s`
                    : "—"}
                </p>
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm font-medium text-muted-foreground">Failed Jobs</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-2xl font-bold text-destructive">{overview.data.failed_jobs}</p>
              </CardContent>
            </Card>
          </>
        ) : null}
      </div>

      {/* Daily trend chart */}
      <Card>
        <CardHeader>
          <CardTitle>Daily Pipeline Trend</CardTitle>
        </CardHeader>
        <CardContent>
          {daily.isLoading ? (
            <Skeleton className="h-64 w-full" />
          ) : chartData.length > 0 ? (
            <ResponsiveContainer width="100%" height={280}>
              <BarChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="day" tick={{ fontSize: 12 }} />
                <YAxis allowDecimals={false} />
                <Tooltip />
                <Legend />
                <Bar dataKey="completed_jobs" name="Completed" fill="#22c55e" stackId="a" />
                <Bar dataKey="failed_jobs" name="Failed" fill="#ef4444" stackId="a" />
              </BarChart>
            </ResponsiveContainer>
          ) : (
            <p className="text-muted-foreground text-sm py-8 text-center">
              No pipeline data for this period.
            </p>
          )}
        </CardContent>
      </Card>

      {/* Step performance table */}
      <Card>
        <CardHeader>
          <CardTitle>Step Performance</CardTitle>
        </CardHeader>
        <CardContent>
          {steps.isLoading ? (
            <Skeleton className="h-40 w-full" />
          ) : steps.data && steps.data.length > 0 ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Step</TableHead>
                  <TableHead className="text-right">Runs</TableHead>
                  <TableHead className="text-right">Avg (ms)</TableHead>
                  <TableHead className="text-right">P50 (ms)</TableHead>
                  <TableHead className="text-right">P95 (ms)</TableHead>
                  <TableHead className="text-right">Failure Rate</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {steps.data.map((s) => (
                  <TableRow key={s.step_name}>
                    <TableCell className="font-medium">{s.step_name}</TableCell>
                    <TableCell className="text-right">{s.total_runs}</TableCell>
                    <TableCell className="text-right">{s.avg_duration_ms}</TableCell>
                    <TableCell className="text-right">{s.p50_duration_ms}</TableCell>
                    <TableCell className="text-right">{s.p95_duration_ms}</TableCell>
                    <TableCell className="text-right">{s.failure_rate}%</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p className="text-muted-foreground text-sm py-4 text-center">
              No step data for this period.
            </p>
          )}
        </CardContent>
      </Card>

      {/* Error summary */}
      <Card>
        <CardHeader>
          <CardTitle>Top Errors</CardTitle>
        </CardHeader>
        <CardContent>
          {errors.isLoading ? (
            <Skeleton className="h-32 w-full" />
          ) : errors.data && errors.data.length > 0 ? (
            <div className="space-y-3">
              {errors.data.map((e, i) => (
                <div key={i} className="flex items-start justify-between gap-4">
                  <p className="text-sm text-muted-foreground flex-1 break-all">
                    {e.error_message}
                  </p>
                  <Badge variant="destructive" className="shrink-0">
                    {e.count}
                  </Badge>
                </div>
              ))}
            </div>
          ) : (
            <p className="text-muted-foreground text-sm py-4 text-center">
              No errors for this period.
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
