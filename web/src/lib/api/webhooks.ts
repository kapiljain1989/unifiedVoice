import apiClient from "./client";
import type { ApiResponse, Webhook, WebhookDelivery, CreateWebhookRequest } from "./types";

export async function fetchWebhooks(): Promise<Webhook[]> {
  const res = await apiClient.get<ApiResponse<Webhook[]>>("/webhooks");
  return res.data.data;
}

export async function createWebhook(req: CreateWebhookRequest): Promise<Webhook> {
  const res = await apiClient.post<ApiResponse<Webhook>>("/webhooks", req);
  return res.data.data;
}

export async function deleteWebhook(id: string): Promise<void> {
  await apiClient.delete(`/webhooks/${id}`);
}

export async function fetchDeliveries(webhookId: string): Promise<WebhookDelivery[]> {
  const res = await apiClient.get<ApiResponse<WebhookDelivery[]>>(`/webhooks/${webhookId}/deliveries`);
  return res.data.data;
}
