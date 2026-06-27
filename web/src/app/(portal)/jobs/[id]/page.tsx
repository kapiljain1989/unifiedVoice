"use client";

import { use } from "react";
import Link from "next/link";
import { ArrowLeft, FileText, XCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { StatusBadge } from "@/components/shared/status-badge";
import { PipelineViewer } from "@/components/jobs/pipeline-viewer";
import { useJob, useCancelJob } from "@/hooks/use-jobs";
import { usePipeline } from "@/hooks/use-pipelines";

function formatFileSize(bytes: number): string {
  if (!bytes) return "-";
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export default function JobDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const { data: job, isLoading: jobLoading } = useJob(id);
  const { data: pipeline, isLoading: pipelineLoading } = usePipeline(id);
  const cancelJob = useCancelJob();

  if (jobLoading || pipelineLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (!job) {
    return <p className="text-muted-foreground">Job not found.</p>;
  }

  const effectiveStatus = pipeline?.status ?? job.status;
  const canCancel = effectiveStatus === "pending" || effectiveStatus === "processing" || effectiveStatus === "queued";
  const hasTranscript = effectiveStatus === "completed" && job.transcript_id;

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2">
        <Button variant="ghost" size="icon" nativeButton={false} render={<Link href="/jobs" />}>
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <h1 className="text-2xl font-bold truncate">{job.file_name}</h1>
        <StatusBadge status={effectiveStatus} />
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Job Details</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3 text-sm">
            <div className="flex justify-between">
              <span className="text-muted-foreground">Job ID</span>
              <code className="text-xs">{job.job_id}</code>
            </div>
            <Separator />
            <div className="flex justify-between">
              <span className="text-muted-foreground">Pipeline</span>
              <span className="capitalize">{job.pipeline}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">Language</span>
              <span className="uppercase">{job.language}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">Priority</span>
              <span className="capitalize">{job.priority}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">File Size</span>
              <span>{formatFileSize(job.file_size_bytes)}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">Provider</span>
              <span className="capitalize">{job.provider}</span>
            </div>
            {job.error_message && (
              <>
                <Separator />
                <div>
                  <span className="text-muted-foreground">Error</span>
                  <p className="text-red-600 mt-1 text-xs">
                    {job.error_message}
                  </p>
                </div>
              </>
            )}
            <Separator />
            <div className="flex gap-2">
              {hasTranscript && (
                <Button size="sm" nativeButton={false} render={<Link href={`/transcripts/${job.transcript_id}`} />}>
                  <FileText className="mr-2 h-4 w-4" />
                  View Transcript
                </Button>
              )}
              {canCancel && (
                <Button
                  variant="destructive"
                  size="sm"
                  onClick={() => cancelJob.mutate(job.job_id)}
                  disabled={cancelJob.isPending}
                >
                  <XCircle className="mr-2 h-4 w-4" />
                  Cancel Job
                </Button>
              )}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Pipeline Progress</CardTitle>
          </CardHeader>
          <CardContent>
            {pipeline?.steps ? (
              <PipelineViewer steps={pipeline.steps} />
            ) : (
              <p className="text-sm text-muted-foreground">
                Pipeline data not available.
              </p>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
