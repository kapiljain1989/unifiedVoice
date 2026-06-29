"use client";

import { useState, useEffect } from "react";
import Link from "next/link";
import { FileText, Search, X } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { StatusBadge } from "@/components/shared/status-badge";
import { EmptyState } from "@/components/empty-state";
import { useTranscripts, useTranscriptSearch } from "@/hooks/use-transcripts";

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

export default function TranscriptsPage() {
  const [page, setPage] = useState(1);
  const [searchQuery, setSearchQuery] = useState("");
  const [debouncedQuery, setDebouncedQuery] = useState("");
  const [searchPage, setSearchPage] = useState(1);

  useEffect(() => {
    const timer = setTimeout(() => setDebouncedQuery(searchQuery), 300);
    return () => clearTimeout(timer);
  }, [searchQuery]);

  useEffect(() => {
    setSearchPage(1);
  }, [debouncedQuery]);

  const isSearching = debouncedQuery.length >= 2;

  const { data, isLoading } = useTranscripts({ page, page_size: 20 });
  const { data: searchData, isLoading: searchLoading } = useTranscriptSearch({
    q: debouncedQuery,
    page: searchPage,
    page_size: 20,
  });

  const transcripts = data?.data ?? [];
  const pagination = data?.pagination;
  const searchResults = searchData?.data ?? [];
  const searchPagination = searchData?.pagination;

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Transcripts</h1>
      </div>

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
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={searchPage <= 1}
                    onClick={() => setSearchPage(searchPage - 1)}
                  >
                    Previous
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={searchPage >= searchPagination.total_pages}
                    onClick={() => setSearchPage(searchPage + 1)}
                  >
                    Next
                  </Button>
                </div>
              </div>
            )}
          </>
        )
      ) : isLoading ? (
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
          action={{ label: "Upload Audio", href: "/upload" }}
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
                    <TableCell>
                      {formatDuration(t.audio_duration_ms)}
                    </TableCell>
                    <TableCell>{t.word_count.toLocaleString()}</TableCell>
                    <TableCell>
                      {(t.confidence * 100).toFixed(0)}%
                    </TableCell>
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

          {pagination && pagination.total_pages > 1 && (
            <div className="flex items-center justify-between">
              <p className="text-sm text-muted-foreground">
                Page {pagination.page} of {pagination.total_pages}
              </p>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page <= 1}
                  onClick={() => setPage(page - 1)}
                >
                  Previous
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page >= pagination.total_pages}
                  onClick={() => setPage(page + 1)}
                >
                  Next
                </Button>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}
