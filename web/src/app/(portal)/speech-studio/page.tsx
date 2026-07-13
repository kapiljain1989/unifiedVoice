"use client";

import { useState } from "react";
import { useSearchParams } from "next/navigation";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { BatchTab } from "@/components/speech-studio/batch-tab";
import { LiveTab } from "@/components/speech-studio/live-tab";
import { TTSTab } from "@/components/speech-studio/tts-tab";
import { RAGTab } from "@/components/speech-studio/rag-tab";

export default function SpeechStudioPage() {
  const searchParams = useSearchParams();
  const batchEnabled = process.env.NEXT_PUBLIC_BATCH_ENABLED !== "false";
  const defaultTab = batchEnabled ? "batch" : "live";
  const initialTab = searchParams.get("tab") || defaultTab;
  const [tab, setTab] = useState(initialTab);

  return (
    <div className="space-y-4">
      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          {batchEnabled && <TabsTrigger value="batch">Batch</TabsTrigger>}
          <TabsTrigger value="live">Live</TabsTrigger>
          <TabsTrigger value="tts">TTS</TabsTrigger>
          <TabsTrigger value="rag">RAG</TabsTrigger>
        </TabsList>
        {batchEnabled && (
          <TabsContent value="batch" className="mt-6">
            <BatchTab />
          </TabsContent>
        )}
        <TabsContent value="live" className="mt-6">
          <LiveTab />
        </TabsContent>
        <TabsContent value="tts" className="mt-6">
          <TTSTab />
        </TabsContent>
        <TabsContent value="rag" className="mt-6">
          <RAGTab />
        </TabsContent>
      </Tabs>
    </div>
  );
}
