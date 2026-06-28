"use client";

import { usePlan, useQuotaStatus, useUsageSummary } from "@/hooks/use-billing";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Progress,
  ProgressIndicator,
  ProgressTrack,
} from "@/components/ui/progress";
import { cn } from "@/lib/utils";

const RESOURCE_LABELS: Record<string, string> = {
  stt_minutes: "STT Minutes",
  storage_bytes: "Storage",
  api_calls: "API Calls",
  streaming_minutes: "Streaming Minutes",
  tts_characters: "TTS Characters",
};

function formatResourceValue(resource: string, value: number): string {
  if (resource === "storage_bytes") {
    const gb = value / (1024 * 1024 * 1024);
    return gb >= 1 ? `${gb.toFixed(1)} GB` : `${(value / (1024 * 1024)).toFixed(1)} MB`;
  }
  if (resource === "stt_minutes" || resource === "streaming_minutes") {
    return `${value.toFixed(1)} min`;
  }
  if (resource === "tts_characters") {
    return value >= 1000 ? `${(value / 1000).toFixed(1)}K` : value.toLocaleString();
  }
  return value.toLocaleString();
}

function formatLimit(resource: string, value: number): string {
  if (resource === "storage_bytes") {
    const gb = value / (1024 * 1024 * 1024);
    return `${gb.toFixed(0)} GB`;
  }
  if (resource === "stt_minutes" || resource === "streaming_minutes") {
    return `${value.toFixed(0)} min`;
  }
  if (resource === "tts_characters") {
    return value >= 1000 ? `${(value / 1000).toFixed(0)}K` : value.toLocaleString();
  }
  return value.toLocaleString();
}

function formatPrice(cents: number): string {
  return `$${(cents / 100).toFixed(0)}`;
}

export default function BillingPage() {
  const { data: plan, isLoading: planLoading } = usePlan();
  const { data: quota, isLoading: quotaLoading } = useQuotaStatus();
  const { data: usage, isLoading: usageLoading } = useUsageSummary();

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>Current Plan</CardTitle>
          <CardDescription>
            Your subscription plan and resource limits.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {planLoading ? (
            <div className="space-y-3">
              <Skeleton className="h-6 w-32" />
              <Skeleton className="h-4 w-48" />
              <Skeleton className="h-20 w-full" />
            </div>
          ) : !plan ? (
            <p className="text-sm text-muted-foreground py-4 text-center">
              Unable to load plan information.
            </p>
          ) : (
            <div className="space-y-4">
              <div className="flex items-center gap-3">
                <Badge variant="default" className="text-sm capitalize">
                  {plan.name}
                </Badge>
                <span className="text-2xl font-bold">
                  {formatPrice(plan.pricing.monthly_price_cents)}/mo
                </span>
                <Badge variant="outline" className="capitalize">
                  {plan.status}
                </Badge>
              </div>
              <div className="grid grid-cols-2 gap-3 sm:grid-cols-5">
                <LimitItem
                  label="STT Minutes"
                  value={formatLimit("stt_minutes", plan.limits.stt_minutes)}
                />
                <LimitItem
                  label="Storage"
                  value={formatLimit("storage_bytes", plan.limits.storage_bytes)}
                />
                <LimitItem
                  label="API Calls"
                  value={formatLimit("api_calls", plan.limits.api_calls)}
                />
                <LimitItem
                  label="Streaming"
                  value={formatLimit("streaming_minutes", plan.limits.streaming_minutes)}
                />
                <LimitItem
                  label="TTS Characters"
                  value={formatLimit("tts_characters", plan.limits.tts_characters)}
                />
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Quota Usage</CardTitle>
          <CardDescription>
            Resource consumption for the current billing period.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {quotaLoading ? (
            <div className="space-y-4">
              {Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="space-y-2">
                  <Skeleton className="h-4 w-32" />
                  <Skeleton className="h-2 w-full" />
                </div>
              ))}
            </div>
          ) : !quota || quota.resources.length === 0 ? (
            <p className="text-sm text-muted-foreground py-4 text-center">
              No quota data available.
            </p>
          ) : (
            <div className="space-y-5">
              {quota.resources.map((r) => (
                <div key={r.resource} className="space-y-1.5">
                  <div className="flex items-center justify-between text-sm">
                    <span className="font-medium">
                      {RESOURCE_LABELS[r.resource] ?? r.resource}
                    </span>
                    <span className="text-muted-foreground tabular-nums">
                      {formatResourceValue(r.resource, r.used)} /{" "}
                      {formatLimit(r.resource, r.limit)}
                    </span>
                  </div>
                  <Progress value={r.percent}>
                    <ProgressTrack>
                      <ProgressIndicator
                        className={cn(
                          r.percent >= 90
                            ? "bg-destructive"
                            : r.percent >= 70
                              ? "bg-yellow-500"
                              : "bg-primary"
                        )}
                      />
                    </ProgressTrack>
                  </Progress>
                  <p className="text-xs text-muted-foreground text-right tabular-nums">
                    {r.percent.toFixed(1)}% used
                  </p>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Usage This Period</CardTitle>
          <CardDescription>
            {usage?.period
              ? `Summary for ${usage.period}`
              : "Resource consumption summary."}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {usageLoading ? (
            <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
              {Array.from({ length: 4 }).map((_, i) => (
                <Skeleton key={i} className="h-16 w-full" />
              ))}
            </div>
          ) : !usage || Object.keys(usage.usage).length === 0 ? (
            <p className="text-sm text-muted-foreground py-4 text-center">
              No usage recorded this period.
            </p>
          ) : (
            <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
              {Object.entries(usage.usage).map(([resource, value]) => (
                <div
                  key={resource}
                  className="rounded-lg border p-3 text-center"
                >
                  <p className="text-xs text-muted-foreground">
                    {RESOURCE_LABELS[resource] ?? resource}
                  </p>
                  <p className="mt-1 text-lg font-semibold tabular-nums">
                    {formatResourceValue(resource, value)}
                  </p>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

function LimitItem({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-lg border p-3 text-center">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="mt-1 text-sm font-semibold">{value}</p>
    </div>
  );
}
