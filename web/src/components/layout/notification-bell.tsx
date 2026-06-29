"use client";

import { useRouter } from "next/navigation";
import { Bell, CheckCircle, XCircle, MinusCircle, CheckCheck } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  useNotifications,
  useUnreadCount,
  useMarkRead,
  useMarkAllRead,
} from "@/hooks/use-notifications";
import type { AppNotification } from "@/lib/api/types";

function timeAgo(dateStr: string): string {
  const now = Date.now();
  const then = new Date(dateStr).getTime();
  const diffSec = Math.floor((now - then) / 1000);

  if (diffSec < 60) return "just now";
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m ago`;
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h ago`;
  return `${Math.floor(diffSec / 86400)}d ago`;
}

function NotificationIcon({ type }: { type: string }) {
  switch (type) {
    case "job.completed":
      return <CheckCircle className="h-4 w-4 shrink-0 text-green-500" />;
    case "job.failed":
      return <XCircle className="h-4 w-4 shrink-0 text-destructive" />;
    case "job.cancelled":
      return <MinusCircle className="h-4 w-4 shrink-0 text-yellow-500" />;
    default:
      return <Bell className="h-4 w-4 shrink-0 text-muted-foreground" />;
  }
}

function NotificationRow({
  notification,
  onSelect,
}: {
  notification: AppNotification;
  onSelect: (n: AppNotification) => void;
}) {
  return (
    <DropdownMenuItem
      className="flex items-start gap-2 px-3 py-2 cursor-pointer"
      onClick={() => onSelect(notification)}
    >
      <NotificationIcon type={notification.type} />
      <div className="flex-1 min-w-0">
        <p
          className={`text-sm leading-tight ${
            notification.read
              ? "text-muted-foreground"
              : "font-medium text-foreground"
          }`}
        >
          {notification.title}
        </p>
        {notification.message && (
          <p className="text-xs text-muted-foreground truncate mt-0.5">
            {notification.message}
          </p>
        )}
        <p className="text-xs text-muted-foreground mt-0.5">
          {timeAgo(notification.created_at)}
        </p>
      </div>
      {!notification.read && (
        <span className="mt-1 h-2 w-2 shrink-0 rounded-full bg-blue-500" />
      )}
    </DropdownMenuItem>
  );
}

export function NotificationBell() {
  const router = useRouter();
  const { data: unreadCount = 0 } = useUnreadCount();
  const { data: notifications = [] } = useNotifications(false, 10);
  const markRead = useMarkRead();
  const markAllRead = useMarkAllRead();

  const handleSelect = (notification: AppNotification) => {
    if (!notification.read) {
      markRead.mutate(notification.notification_id);
    }
    if (notification.resource_id) {
      router.push(`/jobs/${notification.resource_id}`);
    }
  };

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button variant="ghost" size="icon" className="relative" />
        }
      >
        <Bell className="h-5 w-5" />
        {unreadCount > 0 && (
          <Badge
            variant="destructive"
            className="absolute -top-1 -right-1 h-5 min-w-5 px-1 text-[10px] flex items-center justify-center"
          >
            {unreadCount > 99 ? "99+" : unreadCount}
          </Badge>
        )}
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-80">
        <div className="flex items-center justify-between px-3 py-2">
          <p className="text-sm font-semibold">Notifications</p>
          {unreadCount > 0 && (
            <Button
              variant="ghost"
              size="sm"
              className="h-auto px-2 py-1 text-xs"
              onClick={() => markAllRead.mutate()}
            >
              <CheckCheck className="mr-1 h-3 w-3" />
              Mark all read
            </Button>
          )}
        </div>
        <DropdownMenuSeparator />
        {notifications.length === 0 ? (
          <div className="px-3 py-6 text-center">
            <Bell className="mx-auto h-8 w-8 text-muted-foreground/40" />
            <p className="mt-2 text-sm text-muted-foreground">
              No notifications yet
            </p>
          </div>
        ) : (
          <div className="max-h-80 overflow-y-auto">
            {notifications.map((n) => (
              <NotificationRow
                key={n.notification_id}
                notification={n}
                onSelect={handleSelect}
              />
            ))}
          </div>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
