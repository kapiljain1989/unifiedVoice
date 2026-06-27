"use client";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Dropzone } from "@/components/upload/dropzone";
import { UploadConfig } from "@/components/upload/upload-config";
import { UploadProgress } from "@/components/upload/upload-progress";
import { useUploadStore } from "@/stores/upload-store";
import { useUpload } from "@/hooks/use-upload";

export default function UploadPage() {
  const { file, config, isUploading, resultJobId } = useUploadStore();
  const upload = useUpload();

  const handleUpload = () => {
    if (!file) return;
    upload.mutate({
      file,
      config: {
        language: config.language,
        pipeline: config.pipeline,
        priority: config.priority,
        provider: config.provider,
        diarization: config.diarization || undefined,
        expected_speakers: config.diarization
          ? config.expectedSpeakers
          : undefined,
      },
    });
  };

  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <h1 className="text-2xl font-bold">Upload Audio</h1>

      <Card>
        <CardHeader>
          <CardTitle>Audio File</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <Dropzone />
          <UploadProgress />
        </CardContent>
      </Card>

      {!resultJobId && (
        <Card>
          <CardHeader>
            <CardTitle>Pipeline Configuration</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <UploadConfig />
            <Separator />
            <Button
              onClick={handleUpload}
              disabled={!file || isUploading}
              className="w-full"
            >
              {isUploading ? "Uploading..." : "Upload & Process"}
            </Button>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
