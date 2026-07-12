"use client";

import Link from "next/link";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { StatusBadge } from "@/components/shared/status-badge";
import { useJobs } from "@/hooks/use-jobs";
import { usePipelineStatusMap } from "@/hooks/use-pipelines";
import { FileAudio } from "lucide-react";
import { EmptyState } from "@/components/empty-state";

function timeAgo(dateStr: string): string {
  const seconds = Math.floor(
    (Date.now() - new Date(dateStr).getTime()) / 1000
  );
  if (seconds < 60) return "just now";
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  return `${days}d ago`;
}

export function RecentJobsTable() {
  const { data, isLoading } = useJobs({ page_size: 5 });
  const jobs = data?.data ?? [];
  const pipelineStatuses = usePipelineStatusMap(jobs.map((j) => j.job_id));

  return (
    <Card>
      <CardHeader>
        <CardTitle>Recent Jobs</CardTitle>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="space-y-3">
            {Array.from({ length: 3 }).map((_, i) => (
              <Skeleton key={i} className="h-10 w-full" />
            ))}
          </div>
        ) : jobs.length === 0 ? (
          <EmptyState
            icon={FileAudio}
            title="No jobs yet"
            description="Upload an audio file to get started."
            action={{ label: "Upload Audio", href: "/speech-studio?tab=batch" }}
          />
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>File</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Pipeline</TableHead>
                <TableHead className="text-right">Created</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {jobs.map((job) => (
                <TableRow key={job.job_id} className="cursor-pointer">
                  <TableCell>
                    <Link
                      href={`/jobs/${job.job_id}`}
                      className="font-medium hover:underline"
                    >
                      {job.file_name}
                    </Link>
                  </TableCell>
                  <TableCell>
                    <StatusBadge status={pipelineStatuses[job.job_id] ?? job.status} />
                  </TableCell>
                  <TableCell className="capitalize">{job.pipeline}</TableCell>
                  <TableCell className="text-right text-muted-foreground">
                    {timeAgo(job.created_at)}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </CardContent>
    </Card>
  );
}
