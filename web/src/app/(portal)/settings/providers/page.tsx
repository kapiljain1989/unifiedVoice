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
  DialogFooter,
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
import { Trash2, Plus, Loader2, CheckCircle, XCircle, KeyRound } from "lucide-react";
import {
  useProviderSettings,
  useUpsertSetting,
  useDeleteSetting,
  useWellKnownProviders,
} from "@/hooks/use-provider-settings";
import {
  useCredentials,
  useCreateCredential,
  useDeleteCredential,
  useTestCredential,
} from "@/hooks/use-agent-credentials";
import type { CredentialType, TenantSetting, ProviderInfo, AgentCredential, CreateCredentialRequest } from "@/lib/api/types";

const LANGUAGES = [
  { value: "en", label: "English" },
  { value: "hi", label: "Hindi" },
  { value: "es", label: "Spanish" },
  { value: "fr", label: "French" },
  { value: "de", label: "German" },
  { value: "ja", label: "Japanese" },
  { value: "zh", label: "Chinese" },
  { value: "ko", label: "Korean" },
  { value: "pt", label: "Portuguese" },
  { value: "ar", label: "Arabic" },
  { value: "ru", label: "Russian" },
];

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
    extraFields: ["default_model"] as const,
  },
  {
    key: "stt",
    label: "STT",
    credType: "stt_provider" as CredentialType,
    purposes: [
      { value: "stt", label: "Default STT" },
      { value: "stt-batch", label: "Batch STT" },
    ],
    extraFields: ["default_model", "default_language"] as const,
  },
  {
    key: "tts",
    label: "TTS",
    credType: "tts_provider" as CredentialType,
    purposes: [
      { value: "tts", label: "Default TTS" },
      { value: "tts-streaming", label: "Streaming TTS" },
    ],
    extraFields: ["default_model", "default_voice"] as const,
  },
  {
    key: "diarization",
    label: "Diarization",
    credType: "diarization_provider" as CredentialType,
    purposes: [
      { value: "diarization", label: "Default Diarization" },
    ],
    extraFields: ["default_model"] as const,
  },
];

type CategoryDef = (typeof categories)[number];

export default function ProviderSettingsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-lg font-semibold">Provider Settings</h2>
        <p className="text-sm text-muted-foreground">
          Configure provider credentials and default mappings for each service.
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

function CategoryTab({ category }: { category: CategoryDef }) {
  const { data: settings, isLoading: settingsLoading } = useProviderSettings(category.key);
  const { data: providers } = useWellKnownProviders(category.key);
  const { data: allCredentials, isLoading: credsLoading } = useCredentials();
  const deleteSetting = useDeleteSetting(category.key);

  const credentials = allCredentials?.filter(
    (c) => c.credential_type === category.credType
  ) || [];

  return (
    <div className="space-y-6 mt-4">
      {/* Section 1: Your Credentials */}
      <CredentialsSection
        category={category}
        credentials={credentials}
        isLoading={credsLoading}
        providers={providers}
      />

      {/* Section 2: Provider Mappings */}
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
          {settingsLoading ? (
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
                  <TableHead>Credential</TableHead>
                  <TableHead>Model</TableHead>
                  <TableHead>Config</TableHead>
                  <TableHead className="w-16" />
                </TableRow>
              </TableHeader>
              <TableBody>
                {settings.map((s: TenantSetting) => {
                  const cred = credentials.find((c) => c.credential_id === s.credential_id);
                  const configEntries = s.config ? Object.entries(s.config).filter(([, v]) => v) : [];
                  return (
                    <TableRow key={s.purpose}>
                      <TableCell>
                        <Badge variant="secondary">{s.purpose}</Badge>
                      </TableCell>
                      <TableCell className="text-xs">
                        {cred ? (
                          <span>{cred.name} <span className="text-muted-foreground">({cred.provider})</span></span>
                        ) : (
                          <span className="font-mono">{s.credential_id.slice(0, 12)}...</span>
                        )}
                      </TableCell>
                      <TableCell>{s.model || "—"}</TableCell>
                      <TableCell>
                        {configEntries.length > 0 ? (
                          <div className="flex flex-wrap gap-1">
                            {configEntries.map(([k, v]) => (
                              <Badge key={k} variant="outline" className="text-[10px] font-normal">
                                {k}={v}
                              </Badge>
                            ))}
                          </div>
                        ) : (
                          <span className="text-muted-foreground">—</span>
                        )}
                      </TableCell>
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
                  );
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* Section 3: Available Providers */}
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

/* ─── Credentials Section ─── */

function CredentialsSection({
  category,
  credentials,
  isLoading,
  providers,
}: {
  category: CategoryDef;
  credentials: AgentCredential[];
  isLoading: boolean;
  providers?: ProviderInfo[];
}) {
  const [createOpen, setCreateOpen] = useState(false);
  const deleteCredential = useDeleteCredential();
  const testCredential = useTestCredential();
  const [testingId, setTestingId] = useState<string | null>(null);
  const [testResults, setTestResults] = useState<Record<string, "success" | "error">>({});

  const handleTest = (credentialId: string) => {
    setTestingId(credentialId);
    setTestResults((prev) => {
      const next = { ...prev };
      delete next[credentialId];
      return next;
    });
    testCredential.mutate(credentialId, {
      onSuccess: () => {
        setTestResults((prev) => ({ ...prev, [credentialId]: "success" }));
        setTestingId(null);
      },
      onError: () => {
        setTestResults((prev) => ({ ...prev, [credentialId]: "error" }));
        setTestingId(null);
      },
    });
  };

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between pb-4">
        <div>
          <CardTitle className="text-base">
            Your {category.label} Credentials
          </CardTitle>
          <CardDescription>
            API keys and connection details for {category.label} providers.
          </CardDescription>
        </div>
        <Button size="sm" onClick={() => setCreateOpen(true)}>
          <Plus className="h-4 w-4 mr-1" /> New Credential
        </Button>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="space-y-2">
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
          </div>
        ) : credentials.length === 0 ? (
          <div className="py-6 text-center">
            <KeyRound className="h-8 w-8 mx-auto text-muted-foreground mb-2" />
            <p className="text-sm text-muted-foreground">
              No {category.label} credentials yet. Add one to get started.
            </p>
          </div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Provider</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {credentials.map((cred) => (
                <TableRow key={cred.credential_id}>
                  <TableCell className="font-medium">{cred.name}</TableCell>
                  <TableCell>
                    <Badge variant="outline">{cred.provider}</Badge>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-1.5">
                      <Badge
                        variant={cred.status === "active" ? "secondary" : "destructive"}
                        className="text-[10px]"
                      >
                        {cred.status}
                      </Badge>
                      {testResults[cred.credential_id] === "success" && (
                        <CheckCircle className="h-3.5 w-3.5 text-green-500" />
                      )}
                      {testResults[cred.credential_id] === "error" && (
                        <XCircle className="h-3.5 w-3.5 text-destructive" />
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="text-right">
                    <div className="flex items-center justify-end gap-1">
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 text-xs"
                        onClick={() => handleTest(cred.credential_id)}
                        disabled={testingId === cred.credential_id}
                      >
                        {testingId === cred.credential_id ? (
                          <Loader2 className="mr-1 h-3 w-3 animate-spin" />
                        ) : null}
                        Test
                      </Button>
                      <Button
                        size="icon"
                        variant="ghost"
                        className="h-7 w-7"
                        onClick={() => deleteCredential.mutate(cred.credential_id)}
                        disabled={deleteCredential.isPending}
                      >
                        <Trash2 className="h-3.5 w-3.5 text-destructive" />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </CardContent>

      <NewCredentialDialog
        category={category}
        providers={providers}
        open={createOpen}
        onOpenChange={setCreateOpen}
      />
    </Card>
  );
}

/* ─── New Credential Dialog ─── */

function NewCredentialDialog({
  category,
  providers,
  open,
  onOpenChange,
}: {
  category: CategoryDef;
  providers?: ProviderInfo[];
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const createCredential = useCreateCredential();
  const [form, setForm] = useState({
    name: "",
    provider: "",
    apiKey: "",
    baseUrl: "",
    defaultModel: "",
    defaultVoice: "",
    defaultLanguage: "en",
  });

  const selectedProvider = providers?.find((p) => p.name === form.provider);
  const requiresKey = selectedProvider?.requires_key ?? true;

  const handleProviderChange = (providerName: string) => {
    const prov = providers?.find((p) => p.name === providerName);
    setForm((prev) => ({
      ...prev,
      provider: providerName,
      baseUrl: prov?.base_url || "",
      defaultModel: "",
      defaultVoice: "",
    }));
  };

  const resetForm = () => {
    setForm({
      name: "",
      provider: "",
      apiKey: "",
      baseUrl: "",
      defaultModel: "",
      defaultVoice: "",
      defaultLanguage: "en",
    });
  };

  const handleCreate = () => {
    if (!form.name.trim() || !form.provider) return;
    if (requiresKey && !form.apiKey.trim()) return;

    const extra: Record<string, string> = {};
    if (form.defaultModel.trim()) extra.default_model = form.defaultModel.trim();
    if (form.defaultVoice.trim()) extra.default_voice = form.defaultVoice.trim();
    if (category.key === "stt" && form.defaultLanguage) {
      extra.default_language = form.defaultLanguage;
    }

    const req: CreateCredentialRequest = {
      name: form.name.trim(),
      credential_type: category.credType,
      provider: form.provider,
      secret_data: {
        api_key: form.apiKey.trim(),
        base_url: form.baseUrl.trim(),
        extra: Object.keys(extra).length > 0 ? extra : undefined,
      },
    };

    createCredential.mutate(req, {
      onSuccess: () => {
        onOpenChange(false);
        resetForm();
      },
    });
  };

  const canSubmit =
    form.name.trim() &&
    form.provider &&
    (!requiresKey || form.apiKey.trim());

  return (
    <Dialog
      open={open}
      onOpenChange={(v) => {
        onOpenChange(v);
        if (!v) resetForm();
      }}
    >
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>New {category.label} Credential</DialogTitle>
        </DialogHeader>
        <div className="space-y-4">
          {/* Name */}
          <div className="space-y-1.5">
            <Label>Name *</Label>
            <Input
              placeholder={`e.g. ${category.label} Production`}
              value={form.name}
              onChange={(e) => setForm((p) => ({ ...p, name: e.target.value }))}
            />
          </div>

          {/* Provider */}
          <div className="space-y-1.5">
            <Label>Provider *</Label>
            <Select
              value={form.provider || undefined}
              onValueChange={(v) => handleProviderChange(v ?? "")}
            >
              <SelectTrigger>
                <SelectValue placeholder="Select provider..." />
              </SelectTrigger>
              <SelectContent>
                {providers?.map((p) => (
                  <SelectItem key={p.name} value={p.name}>
                    <div className="flex items-center gap-2">
                      {p.label}
                      {!p.requires_key && (
                        <Badge variant="outline" className="text-[9px] px-1 py-0">
                          Local
                        </Badge>
                      )}
                    </div>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {/* API Key — hidden for local providers */}
          {requiresKey && (
            <div className="space-y-1.5">
              <Label>API Key *</Label>
              <Input
                type="password"
                placeholder="sk-..."
                value={form.apiKey}
                onChange={(e) => setForm((p) => ({ ...p, apiKey: e.target.value }))}
              />
            </div>
          )}

          {/* Base URL */}
          {form.provider && (
            <div className="space-y-1.5">
              <Label>Base URL</Label>
              <Input
                placeholder="https://api.example.com"
                value={form.baseUrl}
                onChange={(e) => setForm((p) => ({ ...p, baseUrl: e.target.value }))}
              />
              {selectedProvider && (
                <p className="text-[11px] text-muted-foreground">
                  Default: {selectedProvider.base_url}
                </p>
              )}
            </div>
          )}

          {/* ─── Type-specific fields ─── */}

          {/* Default Model (LLM, STT, TTS, Diarization) */}
          {form.provider && category.extraFields.includes("default_model" as never) && (
            <div className="space-y-1.5">
              <Label>Default Model</Label>
              <Input
                placeholder={
                  selectedProvider?.example_models?.[0] || "e.g. gpt-4o"
                }
                value={form.defaultModel}
                onChange={(e) => setForm((p) => ({ ...p, defaultModel: e.target.value }))}
              />
              {selectedProvider && selectedProvider.example_models.length > 0 && (
                <div className="flex flex-wrap gap-1 mt-1">
                  <span className="text-[11px] text-muted-foreground mr-1">Available:</span>
                  {selectedProvider.example_models.map((m) => (
                    <button
                      type="button"
                      key={m}
                      className="text-[10px] px-1.5 py-0.5 rounded bg-muted hover:bg-muted-foreground/20 transition-colors cursor-pointer"
                      onClick={() => setForm((p) => ({ ...p, defaultModel: m }))}
                    >
                      {m}
                    </button>
                  ))}
                </div>
              )}
            </div>
          )}

          {/* Default Voice (TTS only) */}
          {form.provider && category.extraFields.includes("default_voice" as never) && (
            <div className="space-y-1.5">
              <Label>Default Voice</Label>
              <Input
                placeholder="e.g. alloy, shimmer"
                value={form.defaultVoice}
                onChange={(e) => setForm((p) => ({ ...p, defaultVoice: e.target.value }))}
              />
            </div>
          )}

          {/* Default Language (STT only) */}
          {form.provider && category.extraFields.includes("default_language" as never) && (
            <div className="space-y-1.5">
              <Label>Default Language</Label>
              <Select
                value={form.defaultLanguage}
                onValueChange={(v) => setForm((p) => ({ ...p, defaultLanguage: v ?? "en" }))}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {LANGUAGES.map((lang) => (
                    <SelectItem key={lang.value} value={lang.value}>
                      {lang.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          )}
        </div>

        <DialogFooter>
          <Button
            variant="outline"
            onClick={() => {
              onOpenChange(false);
              resetForm();
            }}
          >
            Cancel
          </Button>
          <Button
            onClick={handleCreate}
            disabled={!canSubmit || createCredential.isPending}
          >
            {createCredential.isPending && (
              <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
            )}
            Create
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/* ─── Add Setting Dialog with model + hyperparameters ─── */

function AddSettingDialog({ category }: { category: CategoryDef }) {
  const [open, setOpen] = useState(false);
  const [purpose, setPurpose] = useState("");
  const [credentialId, setCredentialId] = useState("");
  const [model, setModel] = useState("");
  const [config, setConfig] = useState<Record<string, string>>({});
  const upsert = useUpsertSetting(category.key);
  const { data: credentials } = useCredentials();
  const { data: providers } = useWellKnownProviders(category.key);

  const filtered = credentials?.filter(
    (c) => c.credential_type === category.credType
  );

  const selectedCred = filtered?.find((c) => c.credential_id === credentialId);
  const selectedProvider = providers?.find((p) => p.name === selectedCred?.provider);

  const setConfigField = (key: string, value: string) => {
    setConfig((prev) => ({ ...prev, [key]: value }));
  };

  const resetForm = () => {
    setPurpose("");
    setCredentialId("");
    setModel("");
    setConfig({});
  };

  const handleSubmit = () => {
    if (!purpose || !credentialId) return;
    const cleanConfig = Object.fromEntries(
      Object.entries(config).filter(([, v]) => v !== "")
    );
    upsert.mutate(
      {
        purpose,
        credential_id: credentialId,
        model: model || undefined,
        config: Object.keys(cleanConfig).length > 0 ? cleanConfig : undefined,
      },
      { onSuccess: () => { setOpen(false); resetForm(); } }
    );
  };

  return (
    <Dialog open={open} onOpenChange={(v) => { setOpen(v); if (!v) resetForm(); }}>
      <Button size="sm" onClick={() => setOpen(true)}>
        <Plus className="h-4 w-4 mr-1" /> Add Setting
      </Button>
      <DialogContent className="sm:max-w-lg max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Add {category.label} Setting</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 pt-2">
          {/* Purpose */}
          <div className="space-y-1.5">
            <Label>Purpose *</Label>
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

          {/* Credential */}
          <div className="space-y-1.5">
            <Label>Credential *</Label>
            {filtered && filtered.length > 0 ? (
              <Select value={credentialId} onValueChange={(v) => { setCredentialId(v ?? ""); setModel(""); }}>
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
                No {category.credType.replace(/_/g, " ")} credentials found.
                Create one first using &quot;New Credential&quot; above.
              </p>
            )}
          </div>

          {/* Model — with clickable chips from provider */}
          {credentialId && (
            <div className="space-y-1.5">
              <Label>Model</Label>
              <Input
                value={model}
                onChange={(e) => setModel(e.target.value)}
                placeholder={selectedProvider?.example_models?.[0] || "e.g. gpt-4o"}
              />
              {selectedProvider && selectedProvider.example_models.length > 0 && (
                <div className="flex flex-wrap gap-1 mt-1">
                  {selectedProvider.example_models.map((m) => (
                    <button
                      type="button"
                      key={m}
                      className={`text-[10px] px-1.5 py-0.5 rounded transition-colors cursor-pointer ${
                        model === m
                          ? "bg-primary text-primary-foreground"
                          : "bg-muted hover:bg-muted-foreground/20"
                      }`}
                      onClick={() => setModel(m)}
                    >
                      {m}
                    </button>
                  ))}
                </div>
              )}
            </div>
          )}

          {/* ─── Category-specific hyperparameters ─── */}

          {credentialId && category.key === "llm" && (
            <div className="space-y-3 rounded-md border p-3">
              <p className="text-xs font-medium text-muted-foreground">LLM Hyperparameters</p>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs">Temperature</Label>
                  <Input
                    type="number"
                    step="0.1"
                    min="0"
                    max="2"
                    placeholder="0.7"
                    value={config.temperature ?? ""}
                    onChange={(e) => setConfigField("temperature", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
                <div className="space-y-1">
                  <Label className="text-xs">Max Tokens</Label>
                  <Input
                    type="number"
                    step="1"
                    min="1"
                    placeholder="1024"
                    value={config.max_tokens ?? ""}
                    onChange={(e) => setConfigField("max_tokens", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
                <div className="space-y-1">
                  <Label className="text-xs">Top P</Label>
                  <Input
                    type="number"
                    step="0.05"
                    min="0"
                    max="1"
                    placeholder="1.0"
                    value={config.top_p ?? ""}
                    onChange={(e) => setConfigField("top_p", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
                <div className="space-y-1">
                  <Label className="text-xs">Frequency Penalty</Label>
                  <Input
                    type="number"
                    step="0.1"
                    min="-2"
                    max="2"
                    placeholder="0"
                    value={config.frequency_penalty ?? ""}
                    onChange={(e) => setConfigField("frequency_penalty", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
              </div>
            </div>
          )}

          {credentialId && category.key === "stt" && (
            <div className="space-y-3 rounded-md border p-3">
              <p className="text-xs font-medium text-muted-foreground">STT Parameters</p>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs">Language</Label>
                  <Select
                    value={config.language ?? "en"}
                    onValueChange={(v) => setConfigField("language", v ?? "en")}
                  >
                    <SelectTrigger className="h-8 text-xs">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {LANGUAGES.map((lang) => (
                        <SelectItem key={lang.value} value={lang.value}>
                          {lang.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-1">
                  <Label className="text-xs">VAD Sensitivity</Label>
                  <Input
                    type="number"
                    step="0.1"
                    min="0"
                    max="1"
                    placeholder="0.5"
                    value={config.vad_sensitivity ?? ""}
                    onChange={(e) => setConfigField("vad_sensitivity", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
              </div>
            </div>
          )}

          {credentialId && category.key === "tts" && (
            <div className="space-y-3 rounded-md border p-3">
              <p className="text-xs font-medium text-muted-foreground">TTS Parameters</p>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs">Voice</Label>
                  <Input
                    placeholder="e.g. alloy, shimmer"
                    value={config.voice ?? ""}
                    onChange={(e) => setConfigField("voice", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
                <div className="space-y-1">
                  <Label className="text-xs">Speed</Label>
                  <Input
                    type="number"
                    step="0.1"
                    min="0.5"
                    max="4"
                    placeholder="1.0"
                    value={config.speed ?? ""}
                    onChange={(e) => setConfigField("speed", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
                <div className="space-y-1">
                  <Label className="text-xs">Format</Label>
                  <Select
                    value={config.format ?? "pcm"}
                    onValueChange={(v) => setConfigField("format", v ?? "pcm")}
                  >
                    <SelectTrigger className="h-8 text-xs">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="pcm">PCM</SelectItem>
                      <SelectItem value="mp3">MP3</SelectItem>
                      <SelectItem value="opus">Opus</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-1">
                  <Label className="text-xs">Output Mode</Label>
                  <Select
                    value={config.output_mode ?? "stream"}
                    onValueChange={(v) => setConfigField("output_mode", v ?? "stream")}
                  >
                    <SelectTrigger className="h-8 text-xs">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="stream">Stream (real-time)</SelectItem>
                      <SelectItem value="wav">WAV (outbound calls)</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>
            </div>
          )}

          {credentialId && category.key === "diarization" && (
            <div className="space-y-3 rounded-md border p-3">
              <p className="text-xs font-medium text-muted-foreground">Diarization Parameters</p>
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                  <Label className="text-xs">Min Speakers</Label>
                  <Input
                    type="number"
                    step="1"
                    min="1"
                    max="20"
                    placeholder="1"
                    value={config.min_speakers ?? ""}
                    onChange={(e) => setConfigField("min_speakers", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
                <div className="space-y-1">
                  <Label className="text-xs">Max Speakers</Label>
                  <Input
                    type="number"
                    step="1"
                    min="1"
                    max="20"
                    placeholder="5"
                    value={config.max_speakers ?? ""}
                    onChange={(e) => setConfigField("max_speakers", e.target.value)}
                    className="h-8 text-xs"
                  />
                </div>
              </div>
            </div>
          )}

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
