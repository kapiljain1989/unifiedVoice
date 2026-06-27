import { StatusBadge } from "@/components/shared/status-badge";
import type { Transcript } from "@/lib/api/types";

function formatDuration(ms: number): string {
  if (!ms) return "-";
  const sec = Math.floor(ms / 1000);
  const min = Math.floor(sec / 60);
  const rem = sec % 60;
  return `${min}:${rem.toString().padStart(2, "0")}`;
}

export function TranscriptHeader({ transcript }: { transcript: Transcript }) {
  return (
    <div className="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm">
      <StatusBadge status={transcript.status} />
      <div>
        <span className="text-muted-foreground">Language: </span>
        <span className="uppercase font-medium">{transcript.language}</span>
      </div>
      <div>
        <span className="text-muted-foreground">Duration: </span>
        <span className="font-medium">
          {formatDuration(transcript.audio_duration_ms)}
        </span>
      </div>
      <div>
        <span className="text-muted-foreground">Words: </span>
        <span className="font-medium">
          {transcript.word_count.toLocaleString()}
        </span>
      </div>
      <div>
        <span className="text-muted-foreground">Confidence: </span>
        <span className="font-medium">
          {(transcript.confidence * 100).toFixed(1)}%
        </span>
      </div>
      <div>
        <span className="text-muted-foreground">Provider: </span>
        <span className="font-medium">{transcript.provider}</span>
        {transcript.model && (
          <span className="text-muted-foreground"> / {transcript.model}</span>
        )}
      </div>
    </div>
  );
}
