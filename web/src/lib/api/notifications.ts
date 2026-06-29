import apiClient from "./client";
import type { ApiResponse, AppNotification, UnreadCountResponse } from "./types";

export async function fetchNotifications(
  unreadOnly = false,
  limit = 20
): Promise<AppNotification[]> {
  const params = new URLSearchParams();
  if (unreadOnly) params.set("unread_only", "true");
  if (limit) params.set("limit", String(limit));

  const res = await apiClient.get<
    ApiResponse<{ notifications: AppNotification[] }>
  >(`/notifications?${params.toString()}`);
  return res.data.data.notifications;
}

export async function fetchUnreadCount(): Promise<number> {
  const res = await apiClient.get<ApiResponse<UnreadCountResponse>>(
    "/notifications/unread-count"
  );
  return res.data.data.unread_count;
}

export async function markNotificationRead(id: string): Promise<void> {
  await apiClient.put(`/notifications/${id}/read`);
}

export async function markAllNotificationsRead(): Promise<void> {
  await apiClient.put("/notifications/read-all");
}
