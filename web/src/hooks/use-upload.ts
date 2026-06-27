"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { uploadAudio } from "@/lib/api/jobs";
import { useUploadStore } from "@/stores/upload-store";

export function useUpload() {
  const queryClient = useQueryClient();
  const { setProgress, setUploading, setResult } = useUploadStore();

  return useMutation({
    mutationFn: ({
      file,
      config,
    }: {
      file: File;
      config: {
        language: string;
        pipeline: string;
        priority: string;
        provider: string;
        diarization?: boolean;
        expected_speakers?: number;
      };
    }) => {
      setUploading(true);
      setProgress(0);
      return uploadAudio(file, config, (percent) => setProgress(percent));
    },
    onSuccess: (data) => {
      setResult(data.job_id);
      queryClient.invalidateQueries({ queryKey: ["jobs"] });
      toast.success("Audio uploaded successfully");
    },
    onError: (err: Error) => {
      setUploading(false);
      toast.error(err.message || "Upload failed");
    },
  });
}
