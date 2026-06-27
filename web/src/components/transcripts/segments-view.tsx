"use client";

import { useState } from "react";
import { Pencil, Check, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import type { Segment } from "@/lib/api/types";

const SPEAKER_COLORS = [
  "bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200",
  "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200",
  "bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-200",
  "bg-orange-100 text-orange-800 dark:bg-orange-900 dark:text-orange-200",
  "bg-pink-100 text-pink-800 dark:bg-pink-900 dark:text-pink-200",
  "bg-teal-100 text-teal-800 dark:bg-teal-900 dark:text-teal-200",
  "bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200",
  "bg-cyan-100 text-cyan-800 dark:bg-cyan-900 dark:text-cyan-200",
];

function speakerColor(speaker: string): string {
  let hash = 0;
  for (let i = 0; i < speaker.length; i++) {
    hash = (hash << 5) - hash + speaker.charCodeAt(i);
  }
  return SPEAKER_COLORS[Math.abs(hash) % SPEAKER_COLORS.length];
}

function formatMs(ms: number): string {
  const totalSec = Math.floor(ms / 1000);
  const minutes = Math.floor(totalSec / 60);
  const seconds = totalSec % 60;
  const millis = ms % 1000;
  return `${minutes.toString().padStart(2, "0")}:${seconds
    .toString()
    .padStart(2, "0")}.${millis.toString().padStart(3, "0")}`;
}

interface SegmentsViewProps {
  segments: Segment[];
  onSave: (index: number, text: string) => void;
}

export function SegmentsView({ segments, onSave }: SegmentsViewProps) {
  const [editingIdx, setEditingIdx] = useState<number | null>(null);
  const [editText, setEditText] = useState("");

  const startEdit = (idx: number) => {
    setEditingIdx(idx);
    setEditText(segments[idx].text);
  };

  const cancelEdit = () => {
    setEditingIdx(null);
    setEditText("");
  };

  const saveEdit = () => {
    if (editingIdx !== null) {
      onSave(editingIdx, editText);
      setEditingIdx(null);
      setEditText("");
    }
  };

  return (
    <div className="space-y-2">
      {segments.map((seg) => (
        <div
          key={seg.index}
          className="group flex gap-3 rounded-lg border p-3 hover:bg-muted/30 transition-colors"
        >
          <div className="shrink-0 w-28 pt-0.5">
            <p className="text-xs font-mono text-muted-foreground">
              {formatMs(seg.start_ms)}
            </p>
            <p className="text-xs font-mono text-muted-foreground">
              {formatMs(seg.end_ms)}
            </p>
            {seg.speaker && (
              <Badge
                variant="outline"
                className={cn("mt-1 text-xs border-0", speakerColor(seg.speaker))}
              >
                {seg.speaker}
              </Badge>
            )}
          </div>

          <div className="flex-1 min-w-0">
            {editingIdx === seg.index ? (
              <div className="space-y-2">
                <Textarea
                  value={editText}
                  onChange={(e) => setEditText(e.target.value)}
                  rows={3}
                  className="text-sm"
                />
                <div className="flex gap-1">
                  <Button size="sm" onClick={saveEdit}>
                    <Check className="mr-1 h-3 w-3" />
                    Save
                  </Button>
                  <Button size="sm" variant="outline" onClick={cancelEdit}>
                    <X className="mr-1 h-3 w-3" />
                    Cancel
                  </Button>
                </div>
              </div>
            ) : (
              <p className="text-sm leading-relaxed">{seg.text}</p>
            )}
          </div>

          <div className="shrink-0">
            {editingIdx !== seg.index && (
              <Button
                variant="ghost"
                size="icon"
                className="h-7 w-7 opacity-0 group-hover:opacity-100 transition-opacity"
                onClick={() => startEdit(seg.index)}
              >
                <Pencil className="h-3 w-3" />
              </Button>
            )}
            <div
              className="mt-1 h-1.5 w-8 rounded-full"
              style={{
                backgroundColor: `color-mix(in oklab, green ${Math.round(seg.confidence * 100)}%, red)`,
                opacity: 0.6,
              }}
              title={`${(seg.confidence * 100).toFixed(0)}% confidence`}
            />
          </div>
        </div>
      ))}
    </div>
  );
}
