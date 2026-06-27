"use client";

import Link from "next/link";
import { CheckCircle } from "lucide-react";
import { Progress } from "@/components/ui/progress";
import { Button } from "@/components/ui/button";
import { useUploadStore } from "@/stores/upload-store";

export function UploadProgress() {
  const { uploadProgress, isUploading, resultJobId, reset } = useUploadStore();

  if (resultJobId) {
    return (
      <div className="flex flex-col items-center gap-3 rounded-lg border bg-green-50 dark:bg-green-950/20 p-6 text-center">
        <CheckCircle className="h-10 w-10 text-green-600" />
        <p className="font-medium">Upload successful!</p>
        <p className="text-sm text-muted-foreground">
          Job ID: <code className="text-xs">{resultJobId}</code>
        </p>
        <div className="flex gap-2">
          <Button nativeButton={false} render={<Link href={`/jobs/${resultJobId}`} />}>
            View Job
          </Button>
          <Button variant="outline" onClick={reset}>
            Upload Another
          </Button>
        </div>
      </div>
    );
  }

  if (!isUploading) return null;

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between text-sm">
        <span>Uploading...</span>
        <span>{uploadProgress}%</span>
      </div>
      <Progress value={uploadProgress} />
    </div>
  );
}
