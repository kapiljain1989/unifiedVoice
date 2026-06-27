"use client";

import {
  FileAudio,
  CheckCircle,
  Loader2,
  AlertCircle,
} from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { usePipelineCount } from "@/hooks/use-pipelines";

export function StatCards() {
  const total = usePipelineCount();
  const completed = usePipelineCount("completed");
  const processing = usePipelineCount("processing");
  const failed = usePipelineCount("failed");

  const stats = [
    {
      label: "Total Jobs",
      value: total.data ?? 0,
      icon: FileAudio,
      loading: total.isLoading,
    },
    {
      label: "Completed",
      value: completed.data ?? 0,
      icon: CheckCircle,
      loading: completed.isLoading,
    },
    {
      label: "Processing",
      value: processing.data ?? 0,
      icon: Loader2,
      loading: processing.isLoading,
    },
    {
      label: "Failed",
      value: failed.data ?? 0,
      icon: AlertCircle,
      loading: failed.isLoading,
    },
  ];

  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {stats.map((stat) => (
        <Card key={stat.label}>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              {stat.label}
            </CardTitle>
            <stat.icon className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            {stat.loading ? (
              <Skeleton className="h-8 w-16" />
            ) : (
              <div className="text-2xl font-bold">{stat.value}</div>
            )}
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
