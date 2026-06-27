"use client";

import { useState } from "react";
import { useWebhooks, useCreateWebhook, useDeleteWebhook, useDeliveries } from "@/hooks/use-webhooks";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Trash2, Eye, Plus, Loader2 } from "lucide-react";

const AVAILABLE_EVENTS = [
  "job.created",
  "job.completed",
  "job.failed",
  "pipeline.completed",
];

export default function WebhooksPage() {
  const { data: webhooks, isLoading } = useWebhooks();
  const createWebhook = useCreateWebhook();
  const deleteWebhook = useDeleteWebhook();

  const [url, setUrl] = useState("");
  const [secret, setSecret] = useState("");
  const [selectedEvents, setSelectedEvents] = useState<string[]>([]);
  const [deliveryWebhookId, setDeliveryWebhookId] = useState("");

  function toggleEvent(event: string) {
    setSelectedEvents((prev) =>
      prev.includes(event) ? prev.filter((e) => e !== event) : [...prev, event]
    );
  }

  function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!url || !secret || selectedEvents.length === 0) return;
    createWebhook.mutate(
      { url, events: selectedEvents, secret },
      {
        onSuccess: () => {
          setUrl("");
          setSecret("");
          setSelectedEvents([]);
        },
      }
    );
  }

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>Create Webhook</CardTitle>
          <CardDescription>
            Receive HTTP callbacks when events occur in your pipeline.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleCreate} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="webhook-url">Endpoint URL</Label>
              <Input
                id="webhook-url"
                type="url"
                placeholder="https://example.com/webhook"
                value={url}
                onChange={(e) => setUrl(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="webhook-secret">Signing Secret</Label>
              <Input
                id="webhook-secret"
                type="password"
                placeholder="whsec_..."
                value={secret}
                onChange={(e) => setSecret(e.target.value)}
                required
              />
              <p className="text-xs text-muted-foreground">
                Used to verify webhook signatures via HMAC-SHA256.
              </p>
            </div>
            <div className="space-y-2">
              <Label>Events</Label>
              <div className="flex flex-wrap gap-2">
                {AVAILABLE_EVENTS.map((event) => (
                  <Badge
                    key={event}
                    variant={selectedEvents.includes(event) ? "default" : "outline"}
                    className="cursor-pointer"
                    onClick={() => toggleEvent(event)}
                  >
                    {event}
                  </Badge>
                ))}
              </div>
            </div>
            <Button
              type="submit"
              disabled={createWebhook.isPending || !url || !secret || selectedEvents.length === 0}
            >
              {createWebhook.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : (
                <Plus className="mr-2 h-4 w-4" />
              )}
              Create Webhook
            </Button>
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Registered Webhooks</CardTitle>
          <CardDescription>
            {webhooks?.length ?? 0} webhook{(webhooks?.length ?? 0) !== 1 ? "s" : ""} registered
          </CardDescription>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="space-y-3">
              {Array.from({ length: 3 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : !webhooks || webhooks.length === 0 ? (
            <p className="text-sm text-muted-foreground py-8 text-center">
              No webhooks registered yet. Create one above to get started.
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>URL</TableHead>
                  <TableHead>Events</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Created</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {webhooks.map((webhook) => (
                  <TableRow key={webhook.webhook_id}>
                    <TableCell className="font-mono text-xs max-w-[200px] truncate">
                      {webhook.url}
                    </TableCell>
                    <TableCell>
                      <div className="flex flex-wrap gap-1">
                        {webhook.events.map((event) => (
                          <Badge key={event} variant="secondary" className="text-xs">
                            {event}
                          </Badge>
                        ))}
                      </div>
                    </TableCell>
                    <TableCell>
                      <Badge variant={webhook.enabled ? "default" : "outline"}>
                        {webhook.enabled ? "Active" : "Disabled"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-xs text-muted-foreground">
                      {new Date(webhook.created_at).toLocaleDateString()}
                    </TableCell>
                    <TableCell className="text-right">
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setDeliveryWebhookId(webhook.webhook_id)}
                        >
                          <Eye className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => deleteWebhook.mutate(webhook.webhook_id)}
                          disabled={deleteWebhook.isPending}
                        >
                          <Trash2 className="h-4 w-4 text-destructive" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <DeliveryDialog
        webhookId={deliveryWebhookId}
        open={!!deliveryWebhookId}
        onClose={() => setDeliveryWebhookId("")}
      />
    </div>
  );
}

function DeliveryDialog({
  webhookId,
  open,
  onClose,
}: {
  webhookId: string;
  open: boolean;
  onClose: () => void;
}) {
  const { data: deliveries, isLoading } = useDeliveries(webhookId);

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>Delivery Log</DialogTitle>
          <DialogDescription>
            Recent webhook deliveries and their status.
          </DialogDescription>
        </DialogHeader>
        <ScrollArea className="max-h-[400px]">
          {isLoading ? (
            <div className="space-y-2">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-10 w-full" />
              ))}
            </div>
          ) : !deliveries || deliveries.length === 0 ? (
            <p className="text-sm text-muted-foreground py-8 text-center">
              No deliveries yet.
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Event</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>HTTP</TableHead>
                  <TableHead>Attempt</TableHead>
                  <TableHead>Latency</TableHead>
                  <TableHead>Time</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {deliveries.map((delivery) => (
                  <TableRow key={delivery.delivery_id}>
                    <TableCell className="text-xs">{delivery.event_type}</TableCell>
                    <TableCell>
                      <Badge
                        variant={delivery.status === "delivered" ? "default" : "destructive"}
                        className="text-xs"
                      >
                        {delivery.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-xs font-mono">
                      {delivery.http_status || "—"}
                    </TableCell>
                    <TableCell className="text-xs">{delivery.attempt}</TableCell>
                    <TableCell className="text-xs">
                      {delivery.response_time_ms ? `${delivery.response_time_ms}ms` : "—"}
                    </TableCell>
                    <TableCell className="text-xs text-muted-foreground">
                      {new Date(delivery.created_at).toLocaleString()}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </ScrollArea>
      </DialogContent>
    </Dialog>
  );
}
