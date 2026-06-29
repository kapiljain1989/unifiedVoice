"use client";

import { use, useState } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Skeleton } from "@/components/ui/skeleton";
import { TranscriptHeader } from "@/components/transcripts/transcript-header";
import { SegmentsView } from "@/components/transcripts/segments-view";
import { EnrichmentPanel } from "@/components/transcripts/enrichment-panel";
import { ExportDialog } from "@/components/transcripts/export-dialog";
import { useTranscript, useUpdateTranscript } from "@/hooks/use-transcripts";

export default function TranscriptDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const { data: transcript, isLoading } = useTranscript(id);
  const updateMutation = useUpdateTranscript(id);
  const [tab, setTab] = useState("segments");

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (!transcript) {
    return <p className="text-muted-foreground">Transcript not found.</p>;
  }

  const handleSegmentSave = (index: number, text: string) => {
    const updatedSegments = transcript.segments.map((seg) =>
      seg.index === index ? { ...seg, text } : seg
    );
    updateMutation.mutate({ segments: updatedSegments });
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2">
        <Button variant="ghost" size="icon" nativeButton={false} render={<Link href="/transcripts" />}>
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <h1 className="text-2xl font-bold">Transcript</h1>
        <div className="flex-1" />
        <ExportDialog transcriptId={id} />
      </div>

      <TranscriptHeader transcript={transcript} />

      <Card>
        <CardHeader className="pb-2">
          <CardTitle className="flex items-center justify-between">
            <span>Content</span>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <Tabs value={tab} onValueChange={setTab}>
            <TabsList>
              <TabsTrigger value="segments">Segments</TabsTrigger>
              <TabsTrigger value="fulltext">Full Text</TabsTrigger>
              <TabsTrigger value="enrichment">Enrichment</TabsTrigger>
            </TabsList>
            <TabsContent value="segments" className="mt-4">
              {transcript.segments?.length > 0 ? (
                <SegmentsView
                  segments={transcript.segments}
                  onSave={handleSegmentSave}
                />
              ) : (
                <p className="text-muted-foreground text-sm py-4">
                  No segments available.
                </p>
              )}
            </TabsContent>
            <TabsContent value="fulltext" className="mt-4">
              <div className="prose prose-sm dark:prose-invert max-w-none whitespace-pre-wrap rounded-lg bg-muted/30 p-4">
                {transcript.full_text || (
                  <span className="text-muted-foreground">
                    No text available.
                  </span>
                )}
              </div>
            </TabsContent>
            <TabsContent value="enrichment" className="mt-4">
              <EnrichmentPanel jobId={transcript.job_id} />
            </TabsContent>
          </Tabs>
        </CardContent>
      </Card>
    </div>
  );
}
