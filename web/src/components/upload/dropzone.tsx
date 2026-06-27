"use client";

import { useCallback, useState } from "react";
import { Upload, X, FileAudio } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useUploadStore } from "@/stores/upload-store";

const ACCEPTED_TYPES = [
  "audio/wav",
  "audio/mpeg",
  "audio/mp3",
  "audio/flac",
  "audio/ogg",
  "audio/mp4",
  "audio/x-m4a",
  "audio/webm",
  "audio/x-ms-wma",
  "video/mp4",
  "video/webm",
];

const ACCEPTED_EXT = ".wav,.mp3,.flac,.ogg,.m4a,.webm,.mp4,.wma";

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function Dropzone() {
  const { file, setFile } = useUploadStore();
  const [dragOver, setDragOver] = useState(false);

  const handleFile = useCallback(
    (f: File) => {
      if (
        ACCEPTED_TYPES.includes(f.type) ||
        ACCEPTED_EXT.split(",").some((ext) =>
          f.name.toLowerCase().endsWith(ext)
        )
      ) {
        setFile(f);
      }
    },
    [setFile]
  );

  const onDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      setDragOver(false);
      const f = e.dataTransfer.files[0];
      if (f) handleFile(f);
    },
    [handleFile]
  );

  const onFileSelect = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const f = e.target.files?.[0];
      if (f) handleFile(f);
    },
    [handleFile]
  );

  if (file) {
    return (
      <div className="flex items-center gap-3 rounded-lg border bg-muted/30 p-4">
        <FileAudio className="h-8 w-8 text-primary shrink-0" />
        <div className="flex-1 min-w-0">
          <p className="font-medium truncate">{file.name}</p>
          <p className="text-sm text-muted-foreground">
            {formatFileSize(file.size)}
          </p>
        </div>
        <Button variant="ghost" size="icon" onClick={() => setFile(null)}>
          <X className="h-4 w-4" />
        </Button>
      </div>
    );
  }

  return (
    <div
      onDragOver={(e) => {
        e.preventDefault();
        setDragOver(true);
      }}
      onDragLeave={() => setDragOver(false)}
      onDrop={onDrop}
      className={`flex flex-col items-center justify-center gap-3 rounded-lg border-2 border-dashed p-10 transition-colors ${
        dragOver
          ? "border-primary bg-primary/5"
          : "border-muted-foreground/25 hover:border-primary/50"
      }`}
    >
      <Upload className="h-10 w-10 text-muted-foreground" />
      <div className="text-center">
        <p className="font-medium">Drop your audio file here</p>
        <p className="text-sm text-muted-foreground">
          WAV, MP3, FLAC, OGG, M4A, WebM, MP4
        </p>
      </div>
      <label>
        <input
          type="file"
          accept={ACCEPTED_EXT}
          onChange={onFileSelect}
          className="hidden"
        />
        <Button variant="outline" nativeButton={false} render={<span />}>
          Browse Files
        </Button>
      </label>
    </div>
  );
}
