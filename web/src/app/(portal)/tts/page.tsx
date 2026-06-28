"use client";

import { useState } from "react";
import { Volume2, Play, Loader2 } from "lucide-react";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Label } from "@/components/ui/label";
import { useVoices, useSynthesize, useTTSRequests } from "@/hooks/use-tts";
import { fetchAudioBlob } from "@/lib/api/tts";
import type { TTSRequest } from "@/lib/api/types";

const FORMATS = [
  { value: "mp3", label: "MP3" },
  { value: "wav", label: "WAV" },
  { value: "opus", label: "Opus" },
  { value: "aac", label: "AAC" },
  { value: "flac", label: "FLAC" },
];

const LANGUAGES = [
  { value: "en", label: "English" },
  { value: "es", label: "Spanish" },
  { value: "fr", label: "French" },
  { value: "de", label: "German" },
  { value: "ja", label: "Japanese" },
  { value: "zh", label: "Chinese" },
];

function statusColor(status: TTSRequest["status"]) {
  switch (status) {
    case "completed": return "default";
    case "processing": return "secondary";
    case "failed": return "destructive";
    default: return "outline";
  }
}

export default function TTSPage() {
  const [text, setText] = useState("");
  const [voiceId, setVoiceId] = useState("alloy");
  const [format, setFormat] = useState("mp3");
  const [language, setLanguage] = useState("en");
  const [audioUrl, setAudioUrl] = useState<string | null>(null);

  const { data: voices, isLoading: voicesLoading } = useVoices();
  const { data: history, isLoading: historyLoading } = useTTSRequests(10, 0);
  const synthesize = useSynthesize();

  const loadAudio = async (id: string) => {
    if (audioUrl) URL.revokeObjectURL(audioUrl);
    const blobUrl = await fetchAudioBlob(id);
    setAudioUrl(blobUrl);
  };

  const handleSynthesize = () => {
    if (!text.trim()) return;

    synthesize.mutate(
      { text, voice_id: voiceId, format, language },
      {
        onSuccess: (result) => {
          if (result.id) loadAudio(result.id);
        },
      }
    );
  };

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Volume2 className="h-5 w-5" />
            Text-to-Speech
          </CardTitle>
          <CardDescription>
            Convert text to natural-sounding speech audio
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <Label htmlFor="tts-text">Text</Label>
            <Textarea
              id="tts-text"
              placeholder="Enter text to synthesize..."
              value={text}
              onChange={(e) => setText(e.target.value)}
              rows={4}
              className="mt-1.5"
            />
            <p className="text-xs text-muted-foreground mt-1">
              {text.length} characters
            </p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <Label>Voice</Label>
              {voicesLoading ? (
                <Skeleton className="h-8 w-full mt-1.5" />
              ) : (
                <Select
                  value={voiceId}
                  onValueChange={(v) => { if (v) setVoiceId(v); }}
                >
                  <SelectTrigger className="w-full mt-1.5">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {(voices ?? []).map((voice) => (
                      <SelectItem key={voice.id} value={voice.name.toLowerCase()}>
                        {voice.name} ({voice.gender})
                      </SelectItem>
                    ))}
                    {(!voices || voices.length === 0) && (
                      <>
                        <SelectItem value="alloy">Alloy</SelectItem>
                        <SelectItem value="echo">Echo</SelectItem>
                        <SelectItem value="fable">Fable</SelectItem>
                        <SelectItem value="onyx">Onyx</SelectItem>
                        <SelectItem value="nova">Nova</SelectItem>
                        <SelectItem value="shimmer">Shimmer</SelectItem>
                      </>
                    )}
                  </SelectContent>
                </Select>
              )}
            </div>

            <div>
              <Label>Format</Label>
              <Select
                value={format}
                onValueChange={(v) => { if (v) setFormat(v); }}
              >
                <SelectTrigger className="w-full mt-1.5">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {FORMATS.map((f) => (
                    <SelectItem key={f.value} value={f.value}>
                      {f.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div>
              <Label>Language</Label>
              <Select
                value={language}
                onValueChange={(v) => { if (v) setLanguage(v); }}
              >
                <SelectTrigger className="w-full mt-1.5">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {LANGUAGES.map((l) => (
                    <SelectItem key={l.value} value={l.value}>
                      {l.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>

          <Button
            onClick={handleSynthesize}
            disabled={!text.trim() || synthesize.isPending}
            className="w-full md:w-auto"
          >
            {synthesize.isPending ? (
              <>
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                Synthesizing...
              </>
            ) : (
              <>
                <Play className="mr-2 h-4 w-4" />
                Synthesize
              </>
            )}
          </Button>

          {synthesize.isError && (
            <p className="text-sm text-destructive">
              {synthesize.error?.message ?? "Synthesis failed"}
            </p>
          )}

          {audioUrl && (
            <div className="rounded-lg border p-4">
              <p className="text-sm font-medium mb-2">Generated Audio</p>
              <audio controls src={audioUrl} className="w-full" />
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Recent Requests</CardTitle>
          <CardDescription>Your latest text-to-speech synthesis requests</CardDescription>
        </CardHeader>
        <CardContent>
          {historyLoading ? (
            <div className="space-y-2">
              {Array.from({ length: 3 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : !history?.requests?.length ? (
            <p className="text-sm text-muted-foreground py-4 text-center">
              No synthesis requests yet
            </p>
          ) : (
            <div className="space-y-2">
              {history.requests.map((req) => (
                <div
                  key={req.id}
                  className="flex items-center justify-between rounded-lg border p-3"
                >
                  <div className="flex-1 min-w-0 mr-4">
                    <p className="text-sm truncate">{req.text}</p>
                    <p className="text-xs text-muted-foreground">
                      {req.voice_id} &middot; {req.format} &middot; {req.characters} chars
                      {req.duration_ms ? ` &middot; ${(req.duration_ms / 1000).toFixed(1)}s` : ""}
                    </p>
                  </div>
                  <div className="flex items-center gap-2">
                    <Badge variant={statusColor(req.status)}>{req.status}</Badge>
                    {req.status === "completed" && (
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => loadAudio(req.id)}
                      >
                        <Play className="h-3 w-3" />
                      </Button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
