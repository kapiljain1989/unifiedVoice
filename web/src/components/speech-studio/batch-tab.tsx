"use client";

import { useState, useEffect } from "react";
import Link from "next/link";
import { ChevronDown, ChevronRight, FileText, ListTodo, Search, Upload, X } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table";
import {
  Select, SelectContent, SelectItem, SelectTrigger, SelectValue,
} from "@/components/ui/select";
import { StatusBadge } from "@/components/shared/status-badge";
import { EmptyState } from "@/components/empty-state";
import { Dropzone } from "@/components/upload/dropzone";
import { UploadConfig } from "@/components/upload/upload-config";
import { UploadProgress } from "@/components/upload/upload-progress";
import { useUploadStore } from "@/stores/upload-store";
import { useUpload } from "@/hooks/use-upload";
import { useJobs } from "@/hooks/use-jobs";
import { usePipelineStatusMap } from "@/hooks/use-pipelines";
import { useTranscripts, useTranscriptSearch } from "@/hooks/use-transcripts";
import type { JobStatus } from "@/lib/api/types";

function formatFileSize(bytes: number): string {
  if (!bytes) return "-";
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function formatDuration(ms: number): string {
  if (!ms) return "-";
  const sec = Math.floor(ms / 1000);
  const min = Math.floor(sec / 60);
  const rem = sec % 60;
  return `${min}:${rem.toString().padStart(2, "0")}`;
}

function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function BatchTab() {
  const [uploadOpen, setUploadOpen] = useState(false);
  const [subView, setSubView] = useState<"jobs" | "transcripts">("jobs");

  // Upload state
  const { file, config, isUploading, resultJobId } = useUploadStore();
  const upload = useUpload();

  const handleUpload = () => {
    if (!file) return;
    upload.mutate({
      file,
      config: {
        language: config.language,
        pipeline: config.pipeline,
        priority: config.priority,
        provider: config.provider,
        diarization: config.diarization || undefined,
        expected_speakers: config.diarization ? config.expectedSpeakers : undefined,
      },
    });
  };

  // Jobs state
  const [jobPage, setJobPage] = useState(1);
  const [jobPageSize, setJobPageSize] = useState(20);
  const [jobStatus, setJobStatus] = useState<JobStatus | "all">("all");
  const { data: jobsData, isLoading: jobsLoading } = useJobs({
    page: jobPage,
    page_size: jobPageSize,
    status: jobStatus === "all" ? undefined : jobStatus,
  });
  const jobs = jobsData?.data ?? [];
  const jobPagination = jobsData?.pagination;
  const pipelineStatuses = usePipelineStatusMap(jobs.map((j) => j.job_id));

  // Transcripts state
  const [txPage, setTxPage] = useState(1);
  const [searchQuery, setSearchQuery] = useState("");
  const [debouncedQuery, setDebouncedQuery] = useState("");
  const [searchPage, setSearchPage] = useState(1);

  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedQuery(searchQuery);
      setSearchPage(1);
    }, 300);
    return () => clearTimeout(timer);
  }, [searchQuery]);

  const isSearching = debouncedQuery.length >= 2;
  const { data: txData, isLoading: txLoading } = useTranscripts({ page: txPage, page_size: 20 });
  const { data: searchData, isLoading: searchLoading } = useTranscriptSearch({
    q: debouncedQuery,
    page: searchPage,
    page_size: 20,
  });
  const transcripts = txData?.data ?? [];
  const txPagination = txData?.pagination;
  const searchResults = searchData?.data ?? [];
  const searchPagination = searchData?.pagination;

  return (
    <div className="space-y-6">
      {/* Upload Section */}
      <Card>
        <button
          onClick={() => setUploadOpen(!uploadOpen)}
          className="flex w-full items-center justify-between px-6 py-4 text-left"
        >
          <div className="flex items-center gap-2">
            <Upload className="h-4 w-4" />
            <span className="font-semibold">Upload Audio</span>
          </div>
          {uploadOpen ? (
            <ChevronDown className="h-4 w-4 text-muted-foreground" />
          ) : (
            <ChevronRight className="h-4 w-4 text-muted-foreground" />
          )}
        </button>
        {uploadOpen && (
          <CardContent className="space-y-4 pt-0">
            <Dropzone />
            <UploadProgress />
            {!resultJobId && (
              <>
                <Separator />
                <UploadConfig />
                <Button
                  onClick={handleUpload}
                  disabled={!file || isUploading}
                  className="w-full"
                >
                  {isUploading ? "Uploading..." : "Upload & Process"}
                </Button>
              </>
            )}
          </CardContent>
        )}
      </Card>

      {/* Sub-view toggle */}
      <div className="flex items-center gap-1 rounded-lg bg-muted p-1 w-fit">
        <button
          onClick={() => setSubView("jobs")}
          className={`flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors ${
            subView === "jobs"
              ? "bg-background text-foreground shadow-sm"
              : "text-muted-foreground hover:text-foreground"
          }`}
        >
          <ListTodo className="h-3.5 w-3.5" />
          Jobs
        </button>
        <button
          onClick={() => setSubView("transcripts")}
          className={`flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors ${
            subView === "transcripts"
              ? "bg-background text-foreground shadow-sm"
              : "text-muted-foreground hover:text-foreground"
          }`}
        >
          <FileText className="h-3.5 w-3.5" />
          Transcripts
        </button>
      </div>

      {/* Jobs sub-view */}
      {subView === "jobs" && (
        <div className="space-y-4">
          <div className="flex items-center justify-end gap-2">
            <Select
              value={jobStatus}
              onValueChange={(v) => {
                setJobStatus(v as JobStatus | "all");
                setJobPage(1);
              }}
            >
              <SelectTrigger className="w-36">
                <SelectValue placeholder="Status" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All Status</SelectItem>
                <SelectItem value="queued">Queued</SelectItem>
                <SelectItem value="processing">Processing</SelectItem>
                <SelectItem value="completed">Completed</SelectItem>
                <SelectItem value="failed">Failed</SelectItem>
                <SelectItem value="cancelled">Cancelled</SelectItem>
              </SelectContent>
            </Select>
            <Select
              value={String(jobPageSize)}
              onValueChange={(v) => {
                setJobPageSize(Number(v));
                setJobPage(1);
              }}
            >
              <SelectTrigger className="w-20">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="10">10</SelectItem>
                <SelectItem value="20">20</SelectItem>
                <SelectItem value="50">50</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {jobsLoading ? (
            <div className="space-y-2">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : jobs.length === 0 ? (
            <EmptyState
              icon={ListTodo}
              title="No jobs found"
              description="Upload an audio file to create your first transcription job."
            />
          ) : (
            <>
              <div className="rounded-md border">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>File</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Pipeline</TableHead>
                      <TableHead>Language</TableHead>
                      <TableHead>Size</TableHead>
                      <TableHead className="text-right">Created</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {jobs.map((job) => (
                      <TableRow key={job.job_id}>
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
                        <TableCell className="uppercase">{job.language}</TableCell>
                        <TableCell>{formatFileSize(job.file_size_bytes)}</TableCell>
                        <TableCell className="text-right text-muted-foreground">
                          {formatDate(job.created_at)}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>

              {jobPagination && jobPagination.total_pages > 1 && (
                <div className="flex items-center justify-between">
                  <p className="text-sm text-muted-foreground">
                    Page {jobPagination.page} of {jobPagination.total_pages} ({jobPagination.total} total)
                  </p>
                  <div className="flex gap-2">
                    <Button variant="outline" size="sm" disabled={jobPage <= 1} onClick={() => setJobPage(jobPage - 1)}>
                      Previous
                    </Button>
                    <Button variant="outline" size="sm" disabled={jobPage >= jobPagination.total_pages} onClick={() => setJobPage(jobPage + 1)}>
                      Next
                    </Button>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      )}

      {/* Transcripts sub-view */}
      {subView === "transcripts" && (
        <div className="space-y-4">
          <div className="relative">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="Search transcripts..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="pl-9 pr-9"
            />
            {searchQuery && (
              <button
                onClick={() => setSearchQuery("")}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              >
                <X className="h-4 w-4" />
              </button>
            )}
          </div>

          {isSearching ? (
            searchLoading ? (
              <div className="space-y-3">
                {Array.from({ length: 3 }).map((_, i) => (
                  <Skeleton key={i} className="h-24 w-full" />
                ))}
              </div>
            ) : searchResults.length === 0 ? (
              <EmptyState
                icon={Search}
                title="No results found"
                description={`No transcripts match "${debouncedQuery}".`}
              />
            ) : (
              <>
                <p className="text-sm text-muted-foreground">
                  {searchPagination?.total ?? searchResults.length} result
                  {(searchPagination?.total ?? searchResults.length) !== 1 ? "s" : ""} for &quot;{debouncedQuery}&quot;
                </p>
                <div className="space-y-3">
                  {searchResults.map((r) => (
                    <Link key={r.transcript_id} href={`/transcripts/${r.transcript_id}`}>
                      <Card className="hover:bg-accent/50 transition-colors cursor-pointer">
                        <CardContent className="p-4">
                          <div className="flex items-start justify-between gap-4">
                            <div className="flex-1 min-w-0">
                              <div
                                className="text-sm leading-relaxed [&>em]:font-semibold [&>em]:not-italic [&>em]:bg-yellow-200 [&>em]:dark:bg-yellow-900 [&>em]:px-0.5 [&>em]:rounded"
                                dangerouslySetInnerHTML={{ __html: r.snippet }}
                              />
                              <div className="mt-2 flex items-center gap-3 text-xs text-muted-foreground">
                                <span className="font-mono">{r.transcript_id.slice(0, 12)}...</span>
                                <Badge variant="outline" className="uppercase text-[10px]">
                                  {r.language}
                                </Badge>
                                <StatusBadge status={r.status} />
                                <span>{r.word_count.toLocaleString()} words</span>
                                <span>{formatDuration(r.audio_duration_ms)}</span>
                                <span>{formatDate(r.created_at)}</span>
                              </div>
                            </div>
                            <div className="text-xs text-muted-foreground whitespace-nowrap">
                              Score: {r.score.toFixed(2)}
                            </div>
                          </div>
                        </CardContent>
                      </Card>
                    </Link>
                  ))}
                </div>

                {searchPagination && searchPagination.total_pages > 1 && (
                  <div className="flex items-center justify-between">
                    <p className="text-sm text-muted-foreground">
                      Page {searchPagination.page} of {searchPagination.total_pages}
                    </p>
                    <div className="flex gap-2">
                      <Button variant="outline" size="sm" disabled={searchPage <= 1} onClick={() => setSearchPage(searchPage - 1)}>
                        Previous
                      </Button>
                      <Button variant="outline" size="sm" disabled={searchPage >= searchPagination.total_pages} onClick={() => setSearchPage(searchPage + 1)}>
                        Next
                      </Button>
                    </div>
                  </div>
                )}
              </>
            )
          ) : txLoading ? (
            <div className="space-y-2">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : transcripts.length === 0 ? (
            <EmptyState
              icon={FileText}
              title="No transcripts yet"
              description="Transcripts appear here after audio files are processed."
            />
          ) : (
            <>
              <div className="rounded-md border">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>ID</TableHead>
                      <TableHead>Language</TableHead>
                      <TableHead>Duration</TableHead>
                      <TableHead>Words</TableHead>
                      <TableHead>Confidence</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead className="text-right">Created</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {transcripts.map((t) => (
                      <TableRow key={t.id}>
                        <TableCell>
                          <Link
                            href={`/transcripts/${t.id}`}
                            className="font-medium hover:underline font-mono text-xs"
                          >
                            {t.id.slice(0, 12)}...
                          </Link>
                        </TableCell>
                        <TableCell className="uppercase">{t.language}</TableCell>
                        <TableCell>{formatDuration(t.audio_duration_ms)}</TableCell>
                        <TableCell>{t.word_count.toLocaleString()}</TableCell>
                        <TableCell>{(t.confidence * 100).toFixed(0)}%</TableCell>
                        <TableCell>
                          <StatusBadge status={t.status} />
                        </TableCell>
                        <TableCell className="text-right text-muted-foreground">
                          {formatDate(t.created_at)}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>

              {txPagination && txPagination.total_pages > 1 && (
                <div className="flex items-center justify-between">
                  <p className="text-sm text-muted-foreground">
                    Page {txPagination.page} of {txPagination.total_pages}
                  </p>
                  <div className="flex gap-2">
                    <Button variant="outline" size="sm" disabled={txPage <= 1} onClick={() => setTxPage(txPage - 1)}>
                      Previous
                    </Button>
                    <Button variant="outline" size="sm" disabled={txPage >= txPagination.total_pages} onClick={() => setTxPage(txPage + 1)}>
                      Next
                    </Button>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );
}
