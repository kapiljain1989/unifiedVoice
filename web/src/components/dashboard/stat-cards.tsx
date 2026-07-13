"use client";

import {
  FileAudio,
  CheckCircle,
  Loader2,
  AlertCircle,
  CreditCard,
  Volume2,
} from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { usePipelineCount } from "@/hooks/use-pipelines";
import { useQuotaStatus } from "@/hooks/use-billing";

export function StatCards() {
  const batchEnabled = process.env.NEXT_PUBLIC_BATCH_ENABLED !== "false";
  const total = usePipelineCount();
  const completed = usePipelineCount("completed");
  const processing = usePipelineCount("processing");
  const failed = usePipelineCount("failed");
  const quota = useQuotaStatus();

  const sttQuota = quota.data?.resources.find(
    (r) => r.resource === "stt_minutes"
  );
  const ttsQuota = quota.data?.resources.find(
    (r) => r.resource === "tts_characters"
  );

  const batchStats = [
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

  const quotaStats = [
    {
      label: "STT Quota",
      value: sttQuota
        ? `${sttQuota.used.toFixed(1)} / ${sttQuota.limit.toFixed(0)} min`
        : "—",
      icon: CreditCard,
      loading: quota.isLoading,
    },
    {
      label: "TTS Quota",
      value: ttsQuota
        ? `${ttsQuota.used >= 1000 ? `${(ttsQuota.used / 1000).toFixed(1)}K` : ttsQuota.used.toLocaleString()} / ${ttsQuota.limit >= 1000 ? `${(ttsQuota.limit / 1000).toFixed(0)}K` : ttsQuota.limit.toLocaleString()}`
        : "—",
      icon: Volume2,
      loading: quota.isLoading,
    },
  ];

  const stats = batchEnabled ? [...batchStats, ...quotaStats] : quotaStats;
  const cols = batchEnabled ? "lg:grid-cols-6" : "lg:grid-cols-2";

  return (
    <div className={`grid gap-4 sm:grid-cols-2 ${cols}`}>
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
