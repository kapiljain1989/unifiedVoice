"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import {
  fetchMembers,
  inviteMember,
  updateMemberRole,
  removeMember,
} from "@/lib/api/members";
import { fetchAgentsByUsers, syncMemberAgent } from "@/lib/api/console";

export function useMembers() {
  return useQuery({
    queryKey: ["members"],
    queryFn: fetchMembers,
    staleTime: 30_000,
  });
}

export function useInviteMember() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ email, role }: { email: string; role: string }) =>
      inviteMember(email, role),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["members"] });
      toast.success("Member invited");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to invite member");
    },
  });
}

export function useUpdateMemberRole() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ userId, role }: { userId: string; role: string }) =>
      updateMemberRole(userId, role),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["members"] });
      toast.success("Role updated");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to update role");
    },
  });
}

export function useRemoveMember() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (userId: string) => removeMember(userId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["members"] });
      toast.success("Member removed");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to remove member");
    },
  });
}

export function useAgentsByUsers() {
  return useQuery({
    queryKey: ["console", "agents-by-users"],
    queryFn: fetchAgentsByUsers,
    staleTime: 15_000,
  });
}

export function useSyncMemberAgent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({
      userId,
      email,
      fullName,
      enabled,
    }: {
      userId: string;
      email: string;
      fullName: string;
      enabled: boolean;
    }) => syncMemberAgent(userId, email, fullName, enabled),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["console", "agents-by-users"] });
      queryClient.invalidateQueries({ queryKey: ["console", "agents"] });
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to update calling agent");
    },
  });
}
