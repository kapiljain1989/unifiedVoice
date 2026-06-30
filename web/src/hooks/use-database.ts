"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  testConnection,
  fetchSchema,
  executeQuery,
  textToSQL,
  saveGeneratedQuery,
  createSavedQuery,
  fetchSavedQueries,
  updateSavedQuery,
  deleteSavedQuery,
  executeSavedQuery,
  fetchHistory,
  submitFeedback,
  fetchFeedbackStats,
} from "@/lib/api/database";

export function useDatabaseSchema(credentialId: string) {
  return useQuery({
    queryKey: ["database", "schema", credentialId],
    queryFn: () => fetchSchema(credentialId),
    enabled: !!credentialId,
    staleTime: 60_000,
  });
}

export function useTestConnection() {
  return useMutation({
    mutationFn: (credentialId: string) => testConnection(credentialId),
  });
}

export function useDatabaseQuery() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ credentialId, sql }: { credentialId: string; sql: string }) =>
      executeQuery(credentialId, sql),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["database", "history", vars.credentialId] });
    },
  });
}

export function useTextToSQL() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ credentialId, question }: { credentialId: string; question: string }) =>
      textToSQL(credentialId, question),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["database", "history", vars.credentialId] });
    },
  });
}

export function useSaveGeneratedQuery() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      historyId,
      name,
      description,
    }: {
      historyId: string;
      name: string;
      description: string;
      credentialId: string;
    }) => saveGeneratedQuery(historyId, name, description),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["database", "saved-queries", vars.credentialId] });
    },
  });
}

export function useSavedQueries(credentialId: string) {
  return useQuery({
    queryKey: ["database", "saved-queries", credentialId],
    queryFn: () => fetchSavedQueries(credentialId),
    enabled: !!credentialId,
    staleTime: 10_000,
  });
}

export function useCreateSavedQuery() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      credentialId,
      name,
      description,
      sqlTemplate,
    }: {
      credentialId: string;
      name: string;
      description: string;
      sqlTemplate: string;
    }) => createSavedQuery(credentialId, name, description, sqlTemplate),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["database", "saved-queries", vars.credentialId] });
    },
  });
}

export function useUpdateSavedQuery() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      name,
      description,
      sqlTemplate,
    }: {
      id: string;
      name: string;
      description: string;
      sqlTemplate: string;
      credentialId: string;
    }) => updateSavedQuery(id, name, description, sqlTemplate),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["database", "saved-queries", vars.credentialId] });
    },
  });
}

export function useDeleteSavedQuery() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id }: { id: string; credentialId: string }) => deleteSavedQuery(id),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["database", "saved-queries", vars.credentialId] });
    },
  });
}

export function useExecuteSavedQuery() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      params,
    }: {
      id: string;
      params?: Record<string, string>;
      credentialId: string;
    }) => executeSavedQuery(id, params),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["database", "history", vars.credentialId] });
    },
  });
}

export function useQueryHistory(credentialId: string, limit: number = 50) {
  return useQuery({
    queryKey: ["database", "history", credentialId],
    queryFn: () => fetchHistory(credentialId, limit),
    enabled: !!credentialId,
    staleTime: 5_000,
  });
}

export function useSubmitFeedback() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      historyId,
      rating,
      comment,
    }: {
      historyId: string;
      rating: "good" | "bad";
      comment?: string;
      credentialId: string;
    }) => submitFeedback(historyId, rating, comment),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ["database", "history", vars.credentialId] });
      qc.invalidateQueries({ queryKey: ["database", "stats", vars.credentialId] });
    },
  });
}

export function useFeedbackStats(credentialId: string) {
  return useQuery({
    queryKey: ["database", "stats", credentialId],
    queryFn: () => fetchFeedbackStats(credentialId),
    enabled: !!credentialId,
    staleTime: 30_000,
  });
}
