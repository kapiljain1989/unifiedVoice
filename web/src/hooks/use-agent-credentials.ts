"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  fetchCredentials,
  fetchCredential,
  createCredential,
  updateCredential,
  deleteCredential,
  testCredentialConnection,
} from "@/lib/api/agents";
import type {
  CreateCredentialRequest,
  UpdateCredentialRequest,
} from "@/lib/api/types";

export function useCredentials() {
  return useQuery({
    queryKey: ["credentials"],
    queryFn: () => fetchCredentials(),
    staleTime: 30_000,
  });
}

export function useCredential(credentialId: string) {
  return useQuery({
    queryKey: ["credentials", credentialId],
    queryFn: () => fetchCredential(credentialId),
    enabled: !!credentialId,
    staleTime: 10_000,
  });
}

export function useCreateCredential() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (req: CreateCredentialRequest) => createCredential(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["credentials"] });
    },
  });
}

export function useUpdateCredential(credentialId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (req: UpdateCredentialRequest) =>
      updateCredential(credentialId, req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["credentials"] });
    },
  });
}

export function useDeleteCredential() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (credentialId: string) => deleteCredential(credentialId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["credentials"] });
    },
  });
}

export function useTestCredential() {
  return useMutation({
    mutationFn: (credentialId: string) =>
      testCredentialConnection(credentialId),
  });
}
