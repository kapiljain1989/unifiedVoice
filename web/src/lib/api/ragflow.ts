"use client";

import apiClient from "./client";
import type {
  ApiResponse,
  RAGFlowDataset,
  RAGFlowDocument,
  RAGFlowChatAssistant,
  RAGFlowChunk,
  RetrievalResult,
  CreateRAGFlowDatasetRequest,
  UpdateRAGFlowDatasetRequest,
  CreateRAGFlowChatRequest,
  UpdateRAGFlowChatRequest,
} from "./types";

// --- Datasets ---

export async function fetchDatasets(
  credentialId: string
): Promise<RAGFlowDataset[]> {
  const res = await apiClient.get<ApiResponse<RAGFlowDataset[]>>(
    "/ragflow/datasets",
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function createDataset(
  credentialId: string,
  req: CreateRAGFlowDatasetRequest
): Promise<RAGFlowDataset> {
  const res = await apiClient.post<ApiResponse<RAGFlowDataset>>(
    "/ragflow/datasets",
    req,
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function updateDataset(
  credentialId: string,
  datasetId: string,
  req: UpdateRAGFlowDatasetRequest
): Promise<RAGFlowDataset> {
  const res = await apiClient.put<ApiResponse<RAGFlowDataset>>(
    `/ragflow/datasets/${datasetId}`,
    req,
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function deleteDatasets(
  credentialId: string,
  ids: string[]
): Promise<void> {
  await apiClient.delete("/ragflow/datasets", {
    data: { ids },
    params: { credential_id: credentialId },
  });
}

// --- Documents ---

export async function fetchDocuments(
  credentialId: string,
  datasetId: string
): Promise<RAGFlowDocument[]> {
  const res = await apiClient.get<ApiResponse<RAGFlowDocument[]>>(
    `/ragflow/datasets/${datasetId}/documents`,
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function uploadDocuments(
  credentialId: string,
  datasetId: string,
  files: File[]
): Promise<RAGFlowDocument[]> {
  const formData = new FormData();
  files.forEach((f) => formData.append("file", f));
  const res = await apiClient.post<ApiResponse<RAGFlowDocument[]>>(
    `/ragflow/datasets/${datasetId}/documents`,
    formData,
    {
      params: { credential_id: credentialId },
      headers: { "Content-Type": "multipart/form-data" },
      timeout: 120_000,
    }
  );
  return res.data.data;
}

export async function deleteDocuments(
  credentialId: string,
  datasetId: string,
  docIds: string[]
): Promise<void> {
  await apiClient.delete(`/ragflow/datasets/${datasetId}/documents`, {
    data: { ids: docIds },
    params: { credential_id: credentialId },
  });
}

export async function startParsing(
  credentialId: string,
  datasetId: string,
  docIds: string[]
): Promise<void> {
  await apiClient.post(
    `/ragflow/datasets/${datasetId}/documents/parse`,
    { document_ids: docIds },
    { params: { credential_id: credentialId } }
  );
}

export async function stopParsing(
  credentialId: string,
  datasetId: string,
  docIds: string[]
): Promise<void> {
  await apiClient.delete(`/ragflow/datasets/${datasetId}/documents/parse`, {
    data: { document_ids: docIds },
    params: { credential_id: credentialId },
  });
}

// --- Chat Assistants ---

export async function fetchChats(
  credentialId: string
): Promise<RAGFlowChatAssistant[]> {
  const res = await apiClient.get<ApiResponse<RAGFlowChatAssistant[]>>(
    "/ragflow/chats",
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function createChat(
  credentialId: string,
  req: CreateRAGFlowChatRequest
): Promise<RAGFlowChatAssistant> {
  const res = await apiClient.post<ApiResponse<RAGFlowChatAssistant>>(
    "/ragflow/chats",
    req,
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function updateChat(
  credentialId: string,
  chatId: string,
  req: UpdateRAGFlowChatRequest
): Promise<RAGFlowChatAssistant> {
  const res = await apiClient.put<ApiResponse<RAGFlowChatAssistant>>(
    `/ragflow/chats/${chatId}`,
    req,
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function deleteChats(
  credentialId: string,
  ids: string[]
): Promise<void> {
  await apiClient.delete("/ragflow/chats", {
    data: { ids },
    params: { credential_id: credentialId },
  });
}

// --- Dataset Fields ---

export async function fetchDatasetFields(
  credentialId: string,
  datasetId: string
): Promise<string[]> {
  const res = await apiClient.get<ApiResponse<{ fields: string[] }>>(
    `/ragflow/datasets/${datasetId}/fields`,
    { params: { credential_id: credentialId } }
  );
  return res.data.data.fields;
}

// --- Chunks ---

export async function fetchChunks(
  credentialId: string,
  datasetId: string,
  docId: string
): Promise<RAGFlowChunk[]> {
  const res = await apiClient.get<ApiResponse<RAGFlowChunk[]>>(
    `/ragflow/datasets/${datasetId}/documents/${docId}/chunks`,
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function addChunk(
  credentialId: string,
  datasetId: string,
  docId: string,
  content: string
): Promise<RAGFlowChunk> {
  const res = await apiClient.post<ApiResponse<RAGFlowChunk>>(
    `/ragflow/datasets/${datasetId}/documents/${docId}/chunks`,
    { content },
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function updateChunk(
  credentialId: string,
  datasetId: string,
  docId: string,
  chunkId: string,
  req: { content?: string; available?: boolean }
): Promise<void> {
  await apiClient.patch(
    `/ragflow/datasets/${datasetId}/documents/${docId}/chunks/${chunkId}`,
    req,
    { params: { credential_id: credentialId } }
  );
}

export async function deleteChunks(
  credentialId: string,
  datasetId: string,
  docId: string,
  chunkIds: string[]
): Promise<void> {
  await apiClient.delete(
    `/ragflow/datasets/${datasetId}/documents/${docId}/chunks`,
    {
      data: { ids: chunkIds },
      params: { credential_id: credentialId },
    }
  );
}

// --- Retrieval ---

export async function retrieveChunks(
  credentialId: string,
  datasetId: string,
  question: string,
  topK: number = 5,
  similarityThreshold: number = 0.2,
  rerankId: string = ""
): Promise<RetrievalResult> {
  const body: Record<string, unknown> = {
    question,
    top_k: topK,
    similarity_threshold: similarityThreshold,
  };
  if (rerankId) {
    body.rerank_id = rerankId;
  }
  const res = await apiClient.post<ApiResponse<RetrievalResult>>(
    `/ragflow/datasets/${datasetId}/retrieve`,
    body,
    { params: { credential_id: credentialId }, timeout: 30_000 }
  );
  return res.data.data;
}
