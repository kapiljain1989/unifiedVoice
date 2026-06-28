"use client";

import { useState } from "react";
import {
  useServiceHealth,
  useTenants,
  useFlags,
  useCreateFlag,
  useUpdateFlag,
  useDeleteFlag,
  useConfigs,
  useUpdateConfig,
} from "@/hooks/use-admin";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea";
import { Plus, Trash2, Pencil } from "lucide-react";

function HealthTab() {
  const { data: services, isLoading } = useServiceHealth();

  if (isLoading) {
    return (
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
        {Array.from({ length: 8 }).map((_, i) => (
          <Card key={i}>
            <CardContent className="pt-6">
              <Skeleton className="h-8 w-full" />
            </CardContent>
          </Card>
        ))}
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
      {services?.map((svc) => (
        <Card key={svc.name}>
          <CardContent className="pt-6">
            <div className="flex items-center justify-between">
              <span className="font-medium capitalize">{svc.name}</span>
              <Badge variant={svc.status === "up" ? "default" : "destructive"}>
                {svc.status}
              </Badge>
            </div>
            <p className="text-xs text-muted-foreground mt-2">
              {svc.latency_ms}ms
              {svc.error && ` — ${svc.error}`}
            </p>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

function FlagsTab() {
  const { data: flags, isLoading } = useFlags();
  const createMut = useCreateFlag();
  const updateMut = useUpdateFlag();
  const deleteMut = useDeleteFlag();

  const [createOpen, setCreateOpen] = useState(false);
  const [newKey, setNewKey] = useState("");
  const [newDesc, setNewDesc] = useState("");

  const handleCreate = () => {
    if (!newKey.trim()) return;
    createMut.mutate(
      { key: newKey, description: newDesc, enabled: false },
      {
        onSuccess: () => {
          setCreateOpen(false);
          setNewKey("");
          setNewDesc("");
        },
      }
    );
  };

  if (isLoading) return <Skeleton className="h-40 w-full" />;

  return (
    <div className="space-y-4">
      <div className="flex justify-end">
        <Dialog open={createOpen} onOpenChange={setCreateOpen}>
          <DialogTrigger render={<Button size="sm" />}>
            <Plus className="h-4 w-4 mr-1" /> Add Flag
          </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>Create Feature Flag</DialogTitle>
            </DialogHeader>
            <div className="space-y-4 pt-2">
              <div className="space-y-1">
                <Label>Key</Label>
                <Input
                  value={newKey}
                  onChange={(e) => setNewKey(e.target.value)}
                  placeholder="e.g. enable_new_stt_provider"
                />
              </div>
              <div className="space-y-1">
                <Label>Description</Label>
                <Textarea
                  value={newDesc}
                  onChange={(e) => setNewDesc(e.target.value)}
                  placeholder="What this flag controls"
                />
              </div>
              <Button onClick={handleCreate} disabled={createMut.isPending}>
                Create
              </Button>
            </div>
          </DialogContent>
        </Dialog>
      </div>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Key</TableHead>
            <TableHead>Description</TableHead>
            <TableHead>Tenant</TableHead>
            <TableHead className="text-center">Enabled</TableHead>
            <TableHead className="text-right">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {flags && flags.length > 0 ? (
            flags.map((flag) => (
              <TableRow key={flag.id}>
                <TableCell className="font-mono text-sm">{flag.key}</TableCell>
                <TableCell className="text-muted-foreground text-sm max-w-xs truncate">
                  {flag.description || "—"}
                </TableCell>
                <TableCell className="text-sm">
                  {flag.tenant_id || "Global"}
                </TableCell>
                <TableCell className="text-center">
                  <Switch
                    checked={flag.enabled}
                    onCheckedChange={(enabled) =>
                      updateMut.mutate({ id: flag.id, req: { enabled } })
                    }
                  />
                </TableCell>
                <TableCell className="text-right">
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => deleteMut.mutate(flag.id)}
                  >
                    <Trash2 className="h-4 w-4 text-destructive" />
                  </Button>
                </TableCell>
              </TableRow>
            ))
          ) : (
            <TableRow>
              <TableCell colSpan={5} className="text-center text-muted-foreground py-8">
                No feature flags configured.
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  );
}

function TenantsTab() {
  const { data: tenants, isLoading } = useTenants();

  if (isLoading) return <Skeleton className="h-40 w-full" />;

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Organization</TableHead>
          <TableHead>Plan</TableHead>
          <TableHead className="text-right">STT Usage</TableHead>
          <TableHead className="text-right">TTS Usage</TableHead>
          <TableHead className="text-right">Members</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {tenants && tenants.length > 0 ? (
          tenants.map((t) => (
            <TableRow key={t.tenant_id}>
              <TableCell className="font-medium">{t.org_name}</TableCell>
              <TableCell>
                <Badge variant="outline">{t.plan_name || t.plan_id || "Free"}</Badge>
              </TableCell>
              <TableCell className="text-right">
                {t.stt_minutes_used.toFixed(1)} / {t.stt_minutes_limit} min
              </TableCell>
              <TableCell className="text-right">
                {(t.tts_characters_used ?? 0).toLocaleString()} / {(t.tts_characters_limit ?? 0).toLocaleString()}
              </TableCell>
              <TableCell className="text-right">{t.member_count}</TableCell>
            </TableRow>
          ))
        ) : (
          <TableRow>
            <TableCell colSpan={5} className="text-center text-muted-foreground py-8">
              No tenants found.
            </TableCell>
          </TableRow>
        )}
      </TableBody>
    </Table>
  );
}

function ConfigTab() {
  const { data: configs, isLoading } = useConfigs();
  const updateMut = useUpdateConfig();

  const [editKey, setEditKey] = useState<string | null>(null);
  const [editValue, setEditValue] = useState("");
  const [editDesc, setEditDesc] = useState("");

  if (isLoading) return <Skeleton className="h-40 w-full" />;

  return (
    <div className="space-y-4">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Key</TableHead>
            <TableHead>Value</TableHead>
            <TableHead>Description</TableHead>
            <TableHead className="text-right">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {configs && configs.length > 0 ? (
            configs.map((cfg) => (
              <TableRow key={cfg.key}>
                <TableCell className="font-mono text-sm">{cfg.key}</TableCell>
                <TableCell className="text-sm max-w-xs truncate">{cfg.value}</TableCell>
                <TableCell className="text-muted-foreground text-sm max-w-xs truncate">
                  {cfg.description || "—"}
                </TableCell>
                <TableCell className="text-right">
                  <Dialog
                    open={editKey === cfg.key}
                    onOpenChange={(open) => {
                      if (open) {
                        setEditKey(cfg.key);
                        setEditValue(cfg.value);
                        setEditDesc(cfg.description);
                      } else {
                        setEditKey(null);
                      }
                    }}
                  >
                    <DialogTrigger render={<Button variant="ghost" size="icon" />}>
                      <Pencil className="h-4 w-4" />
                    </DialogTrigger>
                    <DialogContent>
                      <DialogHeader>
                        <DialogTitle>Edit: {cfg.key}</DialogTitle>
                      </DialogHeader>
                      <div className="space-y-4 pt-2">
                        <div className="space-y-1">
                          <Label>Value</Label>
                          <Textarea
                            value={editValue}
                            onChange={(e) => setEditValue(e.target.value)}
                          />
                        </div>
                        <div className="space-y-1">
                          <Label>Description</Label>
                          <Input
                            value={editDesc}
                            onChange={(e) => setEditDesc(e.target.value)}
                          />
                        </div>
                        <Button
                          onClick={() => {
                            updateMut.mutate(
                              { key: cfg.key, req: { value: editValue, description: editDesc } },
                              { onSuccess: () => setEditKey(null) }
                            );
                          }}
                          disabled={updateMut.isPending}
                        >
                          Save
                        </Button>
                      </div>
                    </DialogContent>
                  </Dialog>
                </TableCell>
              </TableRow>
            ))
          ) : (
            <TableRow>
              <TableCell colSpan={4} className="text-center text-muted-foreground py-8">
                No configuration entries.
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  );
}

export default function AdminPage() {
  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Admin</h1>

      <Tabs defaultValue="health">
        <TabsList>
          <TabsTrigger value="health">System Health</TabsTrigger>
          <TabsTrigger value="flags">Feature Flags</TabsTrigger>
          <TabsTrigger value="tenants">Tenants</TabsTrigger>
          <TabsTrigger value="config">Configuration</TabsTrigger>
        </TabsList>

        <TabsContent value="health" className="mt-4">
          <HealthTab />
        </TabsContent>

        <TabsContent value="flags" className="mt-4">
          <FlagsTab />
        </TabsContent>

        <TabsContent value="tenants" className="mt-4">
          <TenantsTab />
        </TabsContent>

        <TabsContent value="config" className="mt-4">
          <ConfigTab />
        </TabsContent>
      </Tabs>
    </div>
  );
}
