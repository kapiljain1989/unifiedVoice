"use client";

import apiClient from "./client";
import type {
  ApiResponse,
  DatabaseTableSchema,
  SavedQuery,
  QueryResult,
  TextToSQLResult,
  QueryHistoryEntry,
  FeedbackStats,
} from "./types";

export async function testConnection(credentialId: string): Promise<void> {
  await apiClient.post("/database/test-connection", { credential_id: credentialId });
}

export async function fetchSchema(credentialId: string): Promise<DatabaseTableSchema[]> {
  const res = await apiClient.get<ApiResponse<DatabaseTableSchema[]>>(
    "/database/schema",
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function executeQuery(credentialId: string, sql: string): Promise<QueryResult> {
  const res = await apiClient.post<ApiResponse<QueryResult>>(
    "/database/query",
    { credential_id: credentialId, sql }
  );
  return res.data.data;
}

export async function textToSQL(credentialId: string, question: string): Promise<TextToSQLResult> {
  const res = await apiClient.post<ApiResponse<TextToSQLResult>>(
    "/database/text-to-sql",
    { credential_id: credentialId, question }
  );
  return res.data.data;
}

export async function saveGeneratedQuery(
  historyId: string,
  name: string,
  description: string
): Promise<SavedQuery> {
  const res = await apiClient.post<ApiResponse<SavedQuery>>(
    `/database/text-to-sql/${historyId}/save`,
    { name, description }
  );
  return res.data.data;
}

export async function createSavedQuery(
  credentialId: string,
  name: string,
  description: string,
  sqlTemplate: string
): Promise<SavedQuery> {
  const res = await apiClient.post<ApiResponse<SavedQuery>>(
    "/database/saved-queries",
    { credential_id: credentialId, name, description, sql_template: sqlTemplate }
  );
  return res.data.data;
}

export async function fetchSavedQueries(credentialId: string): Promise<SavedQuery[]> {
  const res = await apiClient.get<ApiResponse<SavedQuery[]>>(
    "/database/saved-queries",
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}

export async function updateSavedQuery(
  id: string,
  name: string,
  description: string,
  sqlTemplate: string
): Promise<void> {
  await apiClient.put(`/database/saved-queries/${id}`, {
    name,
    description,
    sql_template: sqlTemplate,
  });
}

export async function deleteSavedQuery(id: string): Promise<void> {
  await apiClient.delete(`/database/saved-queries/${id}`);
}

export async function executeSavedQuery(
  id: string,
  params: Record<string, string> = {}
): Promise<QueryResult> {
  const res = await apiClient.post<ApiResponse<QueryResult>>(
    `/database/saved-queries/${id}/execute`,
    { params }
  );
  return res.data.data;
}

export async function fetchHistory(
  credentialId: string,
  limit: number = 50
): Promise<QueryHistoryEntry[]> {
  const res = await apiClient.get<ApiResponse<QueryHistoryEntry[]>>(
    "/database/history",
    { params: { credential_id: credentialId, limit } }
  );
  return res.data.data;
}

export async function submitFeedback(
  historyId: string,
  rating: "good" | "bad",
  comment?: string
): Promise<void> {
  await apiClient.post(`/database/history/${historyId}/feedback`, {
    rating,
    comment,
  });
}

export async function fetchFeedbackStats(credentialId: string): Promise<FeedbackStats> {
  const res = await apiClient.get<ApiResponse<FeedbackStats>>(
    "/database/stats",
    { params: { credential_id: credentialId } }
  );
  return res.data.data;
}
