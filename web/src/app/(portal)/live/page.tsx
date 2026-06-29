"use client";

import { useEffect, useRef, useState } from "react";
import { useStreamingSTT } from "@/hooks/use-streaming-stt";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Mic, MicOff, Radio } from "lucide-react";

const LANGUAGES = [
  { value: "auto", label: "Auto Detect" },
  { value: "en", label: "English" },
  { value: "es", label: "Spanish" },
  { value: "fr", label: "French" },
  { value: "de", label: "German" },
  { value: "zh", label: "Chinese" },
  { value: "ja", label: "Japanese" },
  { value: "ko", label: "Korean" },
  { value: "pt", label: "Portuguese" },
  { value: "ar", label: "Arabic" },
  { value: "hi", label: "Hindi" },
];

export default function LivePage() {
  const {
    isConnected,
    isRecording,
    sessionId,
    partial,
    segments,
    error,
    connect,
    disconnect,
  } = useStreamingSTT();

  const [language, setLanguage] = useState("auto");
  const [elapsed, setElapsed] = useState(0);
  const scrollRef = useRef<HTMLDivElement>(null);
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    if (!isRecording) {
      if (timerRef.current) {
        clearInterval(timerRef.current);
        timerRef.current = null;
      }
      return;
    }
    const start = Date.now();
    timerRef.current = setInterval(() => {
      setElapsed(Math.floor((Date.now() - start) / 1000));
    }, 1000);
    return () => {
      if (timerRef.current) clearInterval(timerRef.current);
    };
  }, [isRecording]);

  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [segments, partial]);

  function formatTime(seconds: number) {
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    return `${m}:${s.toString().padStart(2, "0")}`;
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">Live Transcription</h1>
          <p className="text-sm text-muted-foreground">
            Real-time speech-to-text from your microphone.
          </p>
        </div>
        <div className="flex items-center gap-3">
          {isRecording && (
            <div className="flex items-center gap-2 text-sm text-muted-foreground">
              <Radio className="h-4 w-4 animate-pulse text-red-500" />
              <span>{formatTime(elapsed)}</span>
            </div>
          )}
          <Badge variant={isConnected ? "default" : "secondary"}>
            {isConnected ? "Connected" : "Disconnected"}
          </Badge>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Controls</CardTitle>
          <CardDescription>
            Select a language and start recording. Audio is streamed directly to the transcription service.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex items-end gap-4">
            <div className="space-y-2">
              <label className="text-sm font-medium">Language</label>
              <Select
                value={language}
                onValueChange={(v) => { if (v) setLanguage(v); }}
                disabled={isRecording}
              >
                <SelectTrigger className="w-[180px]">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {LANGUAGES.map((lang) => (
                    <SelectItem key={lang.value} value={lang.value}>
                      {lang.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <Button
              size="lg"
              variant={isRecording ? "destructive" : "default"}
              onClick={() => (isRecording ? disconnect() : connect(language))}
            >
              {isRecording ? (
                <>
                  <MicOff className="mr-2 h-4 w-4" />
                  Stop
                </>
              ) : (
                <>
                  <Mic className="mr-2 h-4 w-4" />
                  Start
                </>
              )}
            </Button>
          </div>
          {error && (
            <p className="mt-3 text-sm text-destructive">{error}</p>
          )}
          {sessionId && (
            <p className="mt-2 text-xs text-muted-foreground">
              Session: {sessionId}
            </p>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Transcript</CardTitle>
          <CardDescription>
            {segments.length} segment{segments.length !== 1 ? "s" : ""} captured
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ScrollArea className="h-[400px] rounded-md border p-4" ref={scrollRef}>
            {segments.length === 0 && !partial ? (
              <p className="text-sm text-muted-foreground text-center py-16">
                {isRecording
                  ? "Listening... speak into your microphone."
                  : "Press Start to begin transcribing."}
              </p>
            ) : (
              <div className="space-y-2">
                {segments.map((seg, i) => (
                  <p key={i} className="text-sm leading-relaxed">
                    {seg.text}
                  </p>
                ))}
                {partial && (
                  <p className="text-sm leading-relaxed text-muted-foreground italic">
                    {partial}
                  </p>
                )}
              </div>
            )}
          </ScrollArea>
        </CardContent>
      </Card>
    </div>
  );
}
