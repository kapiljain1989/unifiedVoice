"use client";

import { useState, useRef, useCallback, useEffect } from "react";
import {
  X,
  Play,
  Square,
  Loader2,
  Phone,
  CheckCircle,
  XCircle,
  Clock,
  AlertTriangle,
  Volume2,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { ScrollArea } from "@/components/ui/scroll-area";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { startCampaign, stopCampaign, resetCampaign } from "@/lib/api/console";
import { getAccessToken } from "@/lib/api/client";
import { useCampaignStats } from "@/hooks/use-campaign";
import type { CampaignTaskEntry } from "@/lib/api/console";
import { cn } from "@/lib/utils";

interface RunCampaignPanelProps {
  agentId: string;
  isDeployed: boolean;
  onClose: () => void;
}

function formatDuration(ms: number): string {
  if (ms <= 0) return "-";
  if (ms < 1000) return `${ms}ms`;
  const secs = Math.floor(ms / 1000);
  if (secs < 60) return `${secs}s`;
  const mins = Math.floor(secs / 60);
  const remaining = secs % 60;
  return `${mins}m ${remaining}s`;
}

function timeAgo(dateStr: string): string {
  const diff = Date.now() - new Date(dateStr).getTime();
  const secs = Math.floor(diff / 1000);
  if (secs < 60) return `${secs}s ago`;
  const mins = Math.floor(secs / 60);
  if (mins < 60) return `${mins}m ago`;
  const hrs = Math.floor(mins / 60);
  return `${hrs}h ago`;
}

function taskStatusVariant(
  status: string
): "default" | "secondary" | "destructive" | "outline" {
  switch (status) {
    case "in_progress":
      return "default";
    case "completed":
      return "secondary";
    case "failed":
      return "destructive";
    default:
      return "outline";
  }
}

export function RunCampaignPanel({
  agentId,
  isDeployed,
  onClose,
}: RunCampaignPanelProps) {
  const [concurrency, setConcurrency] = useState(2);
  const [isSpeaking, setIsSpeaking] = useState(false);
  const [activeTaskIndex, setActiveTaskIndex] = useState<number | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const playbackCtxRef = useRef<AudioContext | null>(null);
  const audioQueueRef = useRef<ArrayBuffer[]>([]);
  const isPlayingRef = useRef(false);
  const queryClient = useQueryClient();

  const { data: stats } = useCampaignStats(agentId);

  const isActive = stats?.status === "running" || stats?.status === "preparing";
  const hasStats =
    stats && stats.status !== "idle" && stats.summary && stats.summary.total > 0;
  const hasOutputData =
    stats?.task_log?.some((t) => t.output_text) ?? false;
  const hasSIPData =
    stats?.task_log?.some((t) => t.call_status) ?? false;

  const playNextChunk = useCallback(() => {
    const ctx = playbackCtxRef.current;
    if (!ctx || audioQueueRef.current.length === 0) {
      isPlayingRef.current = false;
      setIsSpeaking(false);
      return;
    }
    if (ctx.state === "suspended") {
      ctx.resume().then(playNextChunk);
      return;
    }
    isPlayingRef.current = true;
    setIsSpeaking(true);
    const chunk = audioQueueRef.current.shift()!;
    const int16 = new Int16Array(chunk);
    const float32 = new Float32Array(int16.length);
    for (let i = 0; i < int16.length; i++) {
      float32[i] = int16[i] / 32768;
    }
    const buffer = ctx.createBuffer(1, float32.length, 16000);
    buffer.copyToChannel(float32, 0);
    const source = ctx.createBufferSource();
    source.buffer = buffer;
    source.connect(ctx.destination);
    source.onended = playNextChunk;
    source.start();
  }, []);

  const connectStream = useCallback(() => {
    const token = getAccessToken();
    if (!token) return;

    const wsBase =
      process.env.NEXT_PUBLIC_AGENT_ENGINE_WS_URL ||
      `${window.location.protocol === "https:" ? "wss:" : "ws:"}//${window.location.host}`;
    const wsUrl = `${wsBase}/v1/campaigns/${agentId}/stream?token=${token}`;

    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;
    ws.binaryType = "arraybuffer";

    const ctx = new AudioContext({ sampleRate: 16000 });
    playbackCtxRef.current = ctx;
    if (ctx.state === "suspended") {
      ctx.resume();
    }

    ws.onmessage = (event) => {
      if (event.data instanceof ArrayBuffer) {
        audioQueueRef.current.push(event.data);
        if (!isPlayingRef.current) {
          playNextChunk();
        }
        return;
      }
      try {
        const msg = JSON.parse(event.data);
        if (msg.type === "task_start") {
          setActiveTaskIndex(msg.index);
        } else if (msg.type === "task_end" || msg.type === "campaign_complete") {
          queryClient.invalidateQueries({
            queryKey: ["campaign-stats", agentId],
          });
        }
      } catch {
        // ignore parse errors
      }
    };

    ws.onclose = () => {
      wsRef.current = null;
    };
  }, [agentId, playNextChunk, queryClient]);

  const disconnectStream = useCallback(() => {
    if (wsRef.current) {
      wsRef.current.close();
      wsRef.current = null;
    }
    if (playbackCtxRef.current) {
      playbackCtxRef.current.close();
      playbackCtxRef.current = null;
    }
    audioQueueRef.current = [];
    isPlayingRef.current = false;
    setIsSpeaking(false);
    setActiveTaskIndex(null);
  }, []);

  useEffect(() => {
    return () => {
      disconnectStream();
    };
  }, [disconnectStream]);

  const start = useMutation({
    mutationFn: () => startCampaign(agentId, concurrency),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ["campaign-stats", agentId],
      });
      setTimeout(() => connectStream(), 500);
    },
  });

  const stop = useMutation({
    mutationFn: () => stopCampaign(agentId),
    onSuccess: () => {
      disconnectStream();
      queryClient.invalidateQueries({
        queryKey: ["campaign-stats", agentId],
      });
    },
  });

  const reset = useMutation({
    mutationFn: () => resetCampaign(agentId),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ["campaign-stats", agentId],
      });
    },
  });

  const isDone =
    stats?.status === "completed" ||
    stats?.status === "stopped" ||
    stats?.status === "failed";

  return (
    <div
      className={cn(
        "border-l bg-background flex flex-col transition-all",
        hasSIPData ? "w-[620px]" : hasOutputData ? "w-[520px]" : hasStats ? "w-[440px]" : "w-80"
      )}
    >
      <div className="flex items-center justify-between border-b px-3 py-2">
        <div className="flex items-center gap-2">
          <Phone className="h-4 w-4" />
          <span className="text-sm font-medium">Run Campaign</span>
          {isSpeaking && (
            <Volume2 className="h-3.5 w-3.5 text-green-600 animate-pulse" />
          )}
        </div>
        <Button variant="ghost" size="icon-xs" onClick={onClose}>
          <X className="h-3.5 w-3.5" />
        </Button>
      </div>

      <div className="flex-1 overflow-y-auto p-4 space-y-4">
        {!isDeployed && (
          <div className="rounded-md border border-amber-200 bg-amber-50 p-3 text-xs text-amber-800 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-200">
            Deploy the agent flow before running a campaign.
          </div>
        )}

        <div className="space-y-2">
          <Label className="text-xs">Concurrent Workers</Label>
          <div className="flex items-center gap-3">
            <input
              type="range"
              min={1}
              max={10}
              value={concurrency}
              onChange={(e) => setConcurrency(parseInt(e.target.value))}
              className="flex-1"
              disabled={isActive}
            />
            <span className="text-sm font-mono w-6 text-center">
              {concurrency}
            </span>
          </div>
          <p className="text-[11px] text-muted-foreground">
            Number of parallel agent sessions the runner will maintain.
          </p>
        </div>

        {isActive ? (
          <Button
            variant="destructive"
            className="w-full"
            onClick={() => stop.mutate()}
            disabled={stop.isPending}
          >
            {stop.isPending ? (
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            ) : (
              <Square className="mr-2 h-4 w-4" />
            )}
            Stop Campaign
          </Button>
        ) : isDone ? (
          <Button
            variant="outline"
            className="w-full"
            onClick={() => reset.mutate()}
            disabled={reset.isPending}
          >
            {reset.isPending ? (
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            ) : (
              <Play className="mr-2 h-4 w-4" />
            )}
            New Campaign
          </Button>
        ) : (
          <Button
            className="w-full"
            onClick={() => start.mutate()}
            disabled={start.isPending || !isDeployed}
          >
            {start.isPending ? (
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            ) : (
              <Play className="mr-2 h-4 w-4" />
            )}
            Start Campaign
          </Button>
        )}

        {stats && stats.status !== "idle" && (
          <div className="rounded-md border p-3 space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-xs text-muted-foreground">Status</span>
              <Badge
                variant={isActive ? "default" : "secondary"}
                className="text-[10px]"
              >
                {stats.status}
              </Badge>
            </div>
            {stats.active_sessions !== undefined && (
              <div className="flex items-center justify-between">
                <span className="text-xs text-muted-foreground">
                  Active Workers
                </span>
                <span className="text-sm font-mono">
                  {stats.active_sessions}
                </span>
              </div>
            )}
            {stats.running_for && (
              <div className="flex items-center justify-between">
                <span className="text-xs text-muted-foreground">
                  Running For
                </span>
                <span className="text-xs font-mono">{stats.running_for}</span>
              </div>
            )}
            {activeTaskIndex !== null && isActive && (
              <div className="flex items-center gap-2 text-xs text-muted-foreground">
                <Volume2 className="h-3 w-3 text-green-600" />
                Playing record #{activeTaskIndex + 1}
              </div>
            )}
            {stats.status === "preparing" && (
              <div className="flex items-center gap-2 text-xs text-muted-foreground">
                <Loader2 className="h-3 w-3 animate-spin" />
                Loading knowledge base records…
              </div>
            )}
            {stats.error && (
              <div className="text-xs text-red-600 break-words">
                {stats.error}
              </div>
            )}
          </div>
        )}

        {hasStats && stats.summary && (
          <>
            <div className="grid grid-cols-2 gap-2">
              <div className="rounded-md border p-2.5">
                <div className="flex items-center gap-1.5 text-[11px] text-muted-foreground">
                  <Clock className="h-3 w-3" />
                  Total Sessions
                </div>
                <p className="text-lg font-semibold mt-0.5">
                  {stats.summary.total}
                </p>
              </div>
              <div className="rounded-md border p-2.5">
                <div className="flex items-center gap-1.5 text-[11px] text-muted-foreground">
                  <CheckCircle className="h-3 w-3 text-green-600" />
                  Completed
                </div>
                <p className="text-lg font-semibold mt-0.5 text-green-600">
                  {stats.summary.completed}
                </p>
              </div>
              <div className="rounded-md border p-2.5">
                <div className="flex items-center gap-1.5 text-[11px] text-muted-foreground">
                  <Clock className="h-3 w-3" />
                  Avg Duration
                </div>
                <p className="text-sm font-semibold mt-0.5">
                  {formatDuration(stats.summary.avg_duration_ms)}
                </p>
              </div>
              <div className="rounded-md border p-2.5">
                <div className="flex items-center gap-1.5 text-[11px] text-muted-foreground">
                  {stats.summary.error_rate > 5 ? (
                    <AlertTriangle className="h-3 w-3 text-red-600" />
                  ) : (
                    <XCircle className="h-3 w-3" />
                  )}
                  Error Rate
                </div>
                <p
                  className={cn(
                    "text-sm font-semibold mt-0.5",
                    stats.summary.error_rate > 5 && "text-red-600"
                  )}
                >
                  {stats.summary.error_rate.toFixed(1)}%
                </p>
              </div>
            </div>

            {stats.task_log && stats.task_log.length > 0 && (
              <div className="space-y-1.5">
                <Label className="text-xs">Session Log</Label>
                <ScrollArea className="max-h-[300px] rounded-md border">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-[10px] h-7 px-2">
                          #
                        </TableHead>
                        <TableHead className="text-[10px] h-7 px-2">
                          Status
                        </TableHead>
                        {hasOutputData && (
                          <TableHead className="text-[10px] h-7 px-2">
                            Output
                          </TableHead>
                        )}
                        {hasSIPData && (
                          <>
                            <TableHead className="text-[10px] h-7 px-2">
                              Phone
                            </TableHead>
                            <TableHead className="text-[10px] h-7 px-2">
                              Call
                            </TableHead>
                          </>
                        )}
                        <TableHead className="text-[10px] h-7 px-2">
                          W
                        </TableHead>
                        <TableHead className="text-[10px] h-7 px-2">
                          Duration
                        </TableHead>
                        <TableHead className="text-[10px] h-7 px-2">
                          Result
                        </TableHead>
                        <TableHead className="text-[10px] h-7 px-2">
                          Time
                        </TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {stats.task_log.map(
                        (task: CampaignTaskEntry, i: number) => (
                          <TableRow
                            key={task.index ?? i}
                            className={cn(
                              activeTaskIndex === task.index && isActive && "bg-green-50 dark:bg-green-950"
                            )}
                          >
                            <TableCell className="text-xs py-1 px-2 font-mono text-muted-foreground">
                              {task.index + 1}
                            </TableCell>
                            <TableCell className="text-xs py-1 px-2">
                              <Badge
                                variant={taskStatusVariant(task.status)}
                                className="text-[9px] px-1 py-0"
                              >
                                {task.status === "in_progress"
                                  ? "active"
                                  : task.status}
                              </Badge>
                            </TableCell>
                            {hasOutputData && (
                              <TableCell
                                className="text-xs py-1 px-2 truncate max-w-[160px]"
                                title={task.output_text}
                              >
                                {task.output_text || "-"}
                              </TableCell>
                            )}
                            {hasSIPData && (
                              <>
                                <TableCell className="text-xs py-1 px-2 font-mono truncate max-w-[100px]" title={task.phone_number}>
                                  {task.phone_number || "-"}
                                </TableCell>
                                <TableCell className="text-xs py-1 px-2">
                                  {task.call_status ? (
                                    <Badge
                                      variant="outline"
                                      className={cn(
                                        "text-[9px] px-1 py-0",
                                        task.call_status === "answered" && "border-green-500 text-green-700 dark:text-green-400",
                                        (task.call_status === "no_answer" || task.call_status === "busy") && "border-amber-500 text-amber-700 dark:text-amber-400",
                                        (task.call_status === "failed" || task.call_status === "rejected") && "border-red-500 text-red-700 dark:text-red-400",
                                      )}
                                    >
                                      {task.call_status}
                                    </Badge>
                                  ) : "-"}
                                </TableCell>
                              </>
                            )}
                            <TableCell className="text-xs py-1 px-2 font-mono">
                              {task.worker_id}
                            </TableCell>
                            <TableCell className="text-xs py-1 px-2 font-mono">
                              {formatDuration(task.duration_ms)}
                            </TableCell>
                            <TableCell className="text-xs py-1 px-2">
                              {task.error ? (
                                <span
                                  className="text-red-600 truncate max-w-[100px] inline-block"
                                  title={task.error}
                                >
                                  {task.error.slice(0, 30)}
                                </span>
                              ) : (
                                task.status === "completed" ? "OK" : "-"
                              )}
                            </TableCell>
                            <TableCell className="text-xs py-1 px-2 text-muted-foreground">
                              {task.started_at
                                ? timeAgo(task.started_at)
                                : "-"}
                            </TableCell>
                          </TableRow>
                        )
                      )}
                    </TableBody>
                  </Table>
                </ScrollArea>
              </div>
            )}
          </>
        )}

        <div className="text-[11px] text-muted-foreground space-y-1.5 pt-2 border-t">
          <p>
            The agent flow controls the campaign loop: it fetches data from
            its knowledge base, processes each item, and updates status.
          </p>
          <p>
            Configure the data source and processing logic in the flow nodes
            before starting.
          </p>
        </div>
      </div>
    </div>
  );
}
