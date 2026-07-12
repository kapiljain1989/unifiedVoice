"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  fetchDatasets,
  createDataset,
  updateDataset,
  deleteDatasets,
  fetchDocuments,
  uploadDocuments,
  deleteDocuments,
  startParsing,
  stopParsing,
  fetchChats,
  createChat,
  updateChat,
  deleteChats,
  fetchDatasetFields,
  fetchChunks,
  addChunk,
  updateChunk,
  deleteChunks,
  retrieveChunks,
} from "@/lib/api/ragflow";
import type {
  CreateRAGFlowDatasetRequest,
  UpdateRAGFlowDatasetRequest,
  CreateRAGFlowChatRequest,
  UpdateRAGFlowChatRequest,
} from "@/lib/api/types";

// --- Datasets ---

export function useRAGFlowDatasets(credentialId: string) {
  return useQuery({
    queryKey: ["ragflow", "datasets", credentialId],
    queryFn: () => fetchDatasets(credentialId),
    enabled: !!credentialId,
    staleTime: 10_000,
  });
}

export function useCreateDataset() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      ...req
    }: { credentialId: string } & CreateRAGFlowDatasetRequest) =>
      createDataset(credentialId, req),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "datasets", vars.credentialId],
      });
    },
  });
}

export function useUpdateDataset() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      ...req
    }: {
      credentialId: string;
      datasetId: string;
    } & UpdateRAGFlowDatasetRequest) =>
      updateDataset(credentialId, datasetId, req),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "datasets", vars.credentialId],
      });
    },
  });
}

export function useDeleteDatasets() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      ids,
    }: {
      credentialId: string;
      ids: string[];
    }) => deleteDatasets(credentialId, ids),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "datasets", vars.credentialId],
      });
    },
  });
}

// --- Documents ---

export function useRAGFlowDocuments(
  credentialId: string,
  datasetId: string,
  hasParsing?: boolean
) {
  return useQuery({
    queryKey: ["ragflow", "documents", credentialId, datasetId],
    queryFn: () => fetchDocuments(credentialId, datasetId),
    enabled: !!credentialId && !!datasetId,
    staleTime: 5_000,
    refetchInterval: hasParsing ? 5_000 : false,
  });
}

export function useUploadDocuments() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      files,
    }: {
      credentialId: string;
      datasetId: string;
      files: File[];
    }) => uploadDocuments(credentialId, datasetId, files),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "documents", vars.credentialId, vars.datasetId],
      });
    },
  });
}

export function useDeleteDocuments() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      docIds,
    }: {
      credentialId: string;
      datasetId: string;
      docIds: string[];
    }) => deleteDocuments(credentialId, datasetId, docIds),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "documents", vars.credentialId, vars.datasetId],
      });
    },
  });
}

export function useStartParsing() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      docIds,
    }: {
      credentialId: string;
      datasetId: string;
      docIds: string[];
    }) => startParsing(credentialId, datasetId, docIds),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "documents", vars.credentialId, vars.datasetId],
      });
    },
  });
}

export function useStopParsing() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      docIds,
    }: {
      credentialId: string;
      datasetId: string;
      docIds: string[];
    }) => stopParsing(credentialId, datasetId, docIds),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "documents", vars.credentialId, vars.datasetId],
      });
    },
  });
}

// --- Chat Assistants ---

export function useRAGFlowChats(credentialId: string) {
  return useQuery({
    queryKey: ["ragflow", "chats", credentialId],
    queryFn: () => fetchChats(credentialId),
    enabled: !!credentialId,
    staleTime: 10_000,
  });
}

export function useCreateChat() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      ...req
    }: { credentialId: string } & CreateRAGFlowChatRequest) =>
      createChat(credentialId, req),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "chats", vars.credentialId],
      });
    },
  });
}

export function useUpdateChat() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      chatId,
      ...req
    }: {
      credentialId: string;
      chatId: string;
    } & UpdateRAGFlowChatRequest) => updateChat(credentialId, chatId, req),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "chats", vars.credentialId],
      });
    },
  });
}

export function useDeleteChats() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      ids,
    }: {
      credentialId: string;
      ids: string[];
    }) => deleteChats(credentialId, ids),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: ["ragflow", "chats", vars.credentialId],
      });
    },
  });
}

// --- Dataset Fields ---

export function useRAGFlowDatasetFields(credentialId: string, datasetId: string) {
  return useQuery({
    queryKey: ["ragflow", "fields", credentialId, datasetId],
    queryFn: () => fetchDatasetFields(credentialId, datasetId),
    enabled: !!credentialId && !!datasetId,
    staleTime: 30_000,
  });
}

// --- Chunks ---

export function useRAGFlowChunks(
  credentialId: string,
  datasetId: string,
  docId: string
) {
  return useQuery({
    queryKey: ["ragflow", "chunks", credentialId, datasetId, docId],
    queryFn: () => fetchChunks(credentialId, datasetId, docId),
    enabled: !!credentialId && !!datasetId && !!docId,
    staleTime: 10_000,
  });
}

export function useAddChunk() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      docId,
      content,
    }: {
      credentialId: string;
      datasetId: string;
      docId: string;
      content: string;
    }) => addChunk(credentialId, datasetId, docId, content),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: [
          "ragflow",
          "chunks",
          vars.credentialId,
          vars.datasetId,
          vars.docId,
        ],
      });
    },
  });
}

export function useUpdateChunk() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      docId,
      chunkId,
      ...req
    }: {
      credentialId: string;
      datasetId: string;
      docId: string;
      chunkId: string;
      content?: string;
      available?: boolean;
    }) => updateChunk(credentialId, datasetId, docId, chunkId, req),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: [
          "ragflow",
          "chunks",
          vars.credentialId,
          vars.datasetId,
          vars.docId,
        ],
      });
    },
  });
}

export function useDeleteChunks() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      docId,
      chunkIds,
    }: {
      credentialId: string;
      datasetId: string;
      docId: string;
      chunkIds: string[];
    }) => deleteChunks(credentialId, datasetId, docId, chunkIds),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({
        queryKey: [
          "ragflow",
          "chunks",
          vars.credentialId,
          vars.datasetId,
          vars.docId,
        ],
      });
    },
  });
}

export function useRetrieveChunks() {
  return useMutation({
    mutationFn: ({
      credentialId,
      datasetId,
      question,
      topK,
      similarityThreshold,
      rerankId,
    }: {
      credentialId: string;
      datasetId: string;
      question: string;
      topK: number;
      similarityThreshold: number;
      rerankId?: string;
    }) =>
      retrieveChunks(
        credentialId,
        datasetId,
        question,
        topK,
        similarityThreshold,
        rerankId
      ),
  });
}
