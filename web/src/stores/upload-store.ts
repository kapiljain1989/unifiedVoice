"use client";

import { create } from "zustand";

export interface UploadConfig {
  language: string;
  pipeline: string;
  priority: string;
  provider: string;
  diarization: boolean;
  expectedSpeakers: number;
}

interface UploadState {
  file: File | null;
  config: UploadConfig;
  uploadProgress: number;
  isUploading: boolean;
  resultJobId: string | null;
  setFile: (file: File | null) => void;
  setConfig: (config: Partial<UploadConfig>) => void;
  setProgress: (progress: number) => void;
  setUploading: (uploading: boolean) => void;
  setResult: (jobId: string) => void;
  reset: () => void;
}

const defaultConfig: UploadConfig = {
  language: "en",
  pipeline: "quick",
  priority: "normal",
  provider: "auto",
  diarization: false,
  expectedSpeakers: 2,
};

export const useUploadStore = create<UploadState>((set) => ({
  file: null,
  config: defaultConfig,
  uploadProgress: 0,
  isUploading: false,
  resultJobId: null,
  setFile: (file) => set({ file, resultJobId: null }),
  setConfig: (partial) =>
    set((state) => ({ config: { ...state.config, ...partial } })),
  setProgress: (uploadProgress) => set({ uploadProgress }),
  setUploading: (isUploading) => set({ isUploading }),
  setResult: (jobId) =>
    set({ resultJobId: jobId, isUploading: false, uploadProgress: 100 }),
  reset: () =>
    set({
      file: null,
      config: defaultConfig,
      uploadProgress: 0,
      isUploading: false,
      resultJobId: null,
    }),
}));
