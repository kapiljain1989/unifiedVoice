"use client";

import { useState } from "react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Trash2, Plus } from "lucide-react";
import {
  useProviderSettings,
  useUpsertSetting,
  useDeleteSetting,
  useWellKnownProviders,
} from "@/hooks/use-provider-settings";
import { useCredentials } from "@/hooks/use-agent-credentials";
import type { CredentialType, TenantSetting, ProviderInfo } from "@/lib/api/types";

const categories = [
  {
    key: "llm",
    label: "LLM",
    credType: "llm_provider" as CredentialType,
    purposes: [
      { value: "default", label: "Default" },
      { value: "voice", label: "Voice Agent" },
      { value: "stt-correction", label: "STT Correction" },
    ],
  },
  {
    key: "stt",
    label: "STT",
    credType: "stt_provider" as CredentialType,
    purposes: [
      { value: "stt", label: "Default STT" },
      { value: "stt-batch", label: "Batch STT" },
    ],
  },
  {
    key: "tts",
    label: "TTS",
    credType: "tts_provider" as CredentialType,
    purposes: [
      { value: "tts", label: "Default TTS" },
      { value: "tts-streaming", label: "Streaming TTS" },
    ],
  },
  {
    key: "diarization",
    label: "Diarization",
    credType: "diarization_provider" as CredentialType,
    purposes: [
      { value: "diarization", label: "Default Diarization" },
    ],
  },
];

export default function ProviderSettingsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-lg font-semibold">Provider Settings</h2>
        <p className="text-sm text-muted-foreground">
          Configure default providers for each service. These settings determine
          which provider and credential is used when no agent-level override is
          specified.
        </p>
      </div>

      <Tabs defaultValue="llm">
        <TabsList>
          {categories.map((cat) => (
            <TabsTrigger key={cat.key} value={cat.key}>
              {cat.label}
            </TabsTrigger>
          ))}
        </TabsList>

        {categories.map((cat) => (
          <TabsContent key={cat.key} value={cat.key}>
            <CategoryTab category={cat} />
          </TabsContent>
        ))}
      </Tabs>
    </div>
  );
}

function CategoryTab({
  category,
}: {
  category: (typeof categories)[number];
}) {
  const { data: settings, isLoading } = useProviderSettings(category.key);
  const { data: providers } = useWellKnownProviders(category.key);
  const deleteSetting = useDeleteSetting(category.key);

  return (
    <div className="space-y-6 mt-4">
      <Card>
        <CardHeader className="flex flex-row items-center justify-between pb-4">
          <div>
            <CardTitle className="text-base">
              {category.label} Provider Mappings
            </CardTitle>
            <CardDescription>
              Map purposes to credentials and models.
            </CardDescription>
          </div>
          <AddSettingDialog category={category} />
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="space-y-2">
              <Skeleton className="h-8 w-full" />
              <Skeleton className="h-8 w-full" />
            </div>
          ) : !settings || settings.length === 0 ? (
            <p className="text-sm text-muted-foreground py-4 text-center">
              No provider settings configured. Click &quot;Add Setting&quot; to get
              started.
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Purpose</TableHead>
                  <TableHead>Credential ID</TableHead>
                  <TableHead>Model</TableHead>
                  <TableHead className="w-16" />
                </TableRow>
              </TableHeader>
              <TableBody>
                {settings.map((s: TenantSetting) => (
                  <TableRow key={s.purpose}>
                    <TableCell>
                      <Badge variant="secondary">{s.purpose}</Badge>
                    </TableCell>
                    <TableCell className="font-mono text-xs">
                      {s.credential_id.slice(0, 12)}...
                    </TableCell>
                    <TableCell>{s.model || "—"}</TableCell>
                    <TableCell>
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => deleteSetting.mutate(s.purpose)}
                        disabled={deleteSetting.isPending}
                      >
                        <Trash2 className="h-4 w-4 text-destructive" />
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {providers && providers.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">
              Available {category.label} Providers
            </CardTitle>
            <CardDescription>
              Well-known providers supported by this service. Create a credential
              for any provider, then map it to a purpose above.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {providers.map((p: ProviderInfo) => (
                <div
                  key={p.name}
                  className="border rounded-lg p-3 space-y-1"
                >
                  <div className="flex items-center gap-2">
                    <span className="font-medium text-sm">{p.label}</span>
                    {!p.requires_key && (
                      <Badge variant="outline" className="text-[10px]">
                        Local
                      </Badge>
                    )}
                  </div>
                  <p className="text-xs text-muted-foreground truncate">
                    {p.base_url}
                  </p>
                  <div className="flex flex-wrap gap-1 mt-1">
                    {p.example_models.slice(0, 3).map((m: string) => (
                      <Badge
                        key={m}
                        variant="secondary"
                        className="text-[10px]"
                      >
                        {m}
                      </Badge>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

function AddSettingDialog({
  category,
}: {
  category: (typeof categories)[number];
}) {
  const [open, setOpen] = useState(false);
  const [purpose, setPurpose] = useState("");
  const [credentialId, setCredentialId] = useState("");
  const [model, setModel] = useState("");
  const upsert = useUpsertSetting(category.key);
  const { data: credentials } = useCredentials();

  const filtered = credentials?.filter(
    (c) => c.credential_type === category.credType
  );

  const handleSubmit = () => {
    if (!purpose || !credentialId) return;
    upsert.mutate(
      { purpose, credential_id: credentialId, model: model || undefined },
      {
        onSuccess: () => {
          setOpen(false);
          setPurpose("");
          setCredentialId("");
          setModel("");
        },
      }
    );
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={<Button size="sm" />}>
        <Plus className="h-4 w-4 mr-1" /> Add Setting
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add {category.label} Setting</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 pt-2">
          <div className="space-y-1.5">
            <Label>Purpose</Label>
            <Select value={purpose} onValueChange={(v) => setPurpose(v ?? "")}>
              <SelectTrigger>
                <SelectValue placeholder="Select purpose..." />
              </SelectTrigger>
              <SelectContent>
                {category.purposes.map((p) => (
                  <SelectItem key={p.value} value={p.value}>
                    {p.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-1.5">
            <Label>Credential</Label>
            {filtered && filtered.length > 0 ? (
              <Select value={credentialId} onValueChange={(v) => setCredentialId(v ?? "")}>
                <SelectTrigger>
                  <SelectValue placeholder="Select credential..." />
                </SelectTrigger>
                <SelectContent>
                  {filtered.map((c) => (
                    <SelectItem key={c.credential_id} value={c.credential_id}>
                      {c.name} ({c.provider})
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            ) : (
              <p className="text-sm text-muted-foreground">
                No {category.credType.replace("_", " ")} credentials found.
                Create one first.
              </p>
            )}
          </div>

          <div className="space-y-1.5">
            <Label>Model (optional)</Label>
            <Input
              value={model}
              onChange={(e) => setModel(e.target.value)}
              placeholder="e.g., gpt-4o, whisper-1"
            />
          </div>

          <Button
            onClick={handleSubmit}
            disabled={!purpose || !credentialId || upsert.isPending}
            className="w-full"
          >
            {upsert.isPending ? "Saving..." : "Save Setting"}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
