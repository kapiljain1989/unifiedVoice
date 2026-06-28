"use client";

import {
  CheckCircle,
  Circle,
  Loader2,
  XCircle,
  SkipForward,
  Send,
} from "lucide-react";
import { cn } from "@/lib/utils";
import type { PipelineStep } from "@/lib/api/types";

const STEP_LABELS: Record<string, string> = {
  ingestion: "Ingestion",
  preprocessing: "Preprocessing",
  language_detection: "Language Detection",
  stt_inference: "STT Inference",
  diarization: "Diarization",
  llm_enrichment: "LLM Enrichment",
  translation: "Translation",
  notification: "Notification",
  tts_synthesis: "TTS Synthesis",
};

const STATUS_ICON: Record<string, React.ReactNode> = {
  completed: <CheckCircle className="h-5 w-5 text-green-600" />,
  in_progress: <Loader2 className="h-5 w-5 text-blue-600 animate-spin" />,
  dispatched: <Send className="h-5 w-5 text-yellow-600" />,
  failed: <XCircle className="h-5 w-5 text-red-600" />,
  skipped: <SkipForward className="h-5 w-5 text-gray-400" />,
  pending: <Circle className="h-5 w-5 text-gray-300" />,
};

function formatDuration(ms: number): string {
  if (!ms) return "";
  if (ms < 1000) return `${ms}ms`;
  return `${(ms / 1000).toFixed(1)}s`;
}

export function PipelineViewer({ steps }: { steps: PipelineStep[] }) {
  return (
    <div className="space-y-1">
      {steps.map((step, i) => (
        <div key={step.step} className="flex items-start gap-3">
          <div className="flex flex-col items-center">
            {STATUS_ICON[step.status] || STATUS_ICON.pending}
            {i < steps.length - 1 && (
              <div
                className={cn(
                  "w-0.5 flex-1 min-h-6",
                  step.status === "completed"
                    ? "bg-green-300 dark:bg-green-800"
                    : "bg-border"
                )}
              />
            )}
          </div>
          <div className="flex-1 pb-4">
            <div className="flex items-center gap-2">
              <span className="font-medium text-sm">
                {STEP_LABELS[step.step] || step.step}
              </span>
              {step.duration_ms > 0 && (
                <span className="text-xs text-muted-foreground">
                  {formatDuration(step.duration_ms)}
                </span>
              )}
            </div>
            {step.provider && (
              <p className="text-xs text-muted-foreground">
                {step.provider}
                {step.model && ` / ${step.model}`}
              </p>
            )}
            {step.error_message && (
              <p className="text-xs text-red-600 mt-0.5">
                {step.error_message}
              </p>
            )}
            {step.status === "in_progress" && step.progress_percent > 0 && (
              <p className="text-xs text-blue-600">
                {step.progress_percent}%
              </p>
            )}
          </div>
        </div>
      ))}
    </div>
  );
}
