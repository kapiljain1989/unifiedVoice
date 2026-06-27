"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { fetchWebhooks, createWebhook, deleteWebhook, fetchDeliveries } from "@/lib/api/webhooks";
import type { CreateWebhookRequest } from "@/lib/api/types";

export function useWebhooks() {
  return useQuery({
    queryKey: ["webhooks"],
    queryFn: fetchWebhooks,
    staleTime: 30_000,
  });
}

export function useCreateWebhook() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (req: CreateWebhookRequest) => createWebhook(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["webhooks"] });
      toast.success("Webhook created");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to create webhook");
    },
  });
}

export function useDeleteWebhook() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => deleteWebhook(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["webhooks"] });
      toast.success("Webhook deleted");
    },
    onError: (err: Error) => {
      toast.error(err.message || "Failed to delete webhook");
    },
  });
}

export function useDeliveries(webhookId: string) {
  return useQuery({
    queryKey: ["deliveries", webhookId],
    queryFn: () => fetchDeliveries(webhookId),
    enabled: !!webhookId,
    staleTime: 10_000,
  });
}
