"use client";

import { useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { Database, Plus, Edit2, Trash2, Loader2, Server } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Card } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  useCredentials,
  useCreateCredential,
  useDeleteCredential,
  useTestCredential,
} from "@/hooks/use-agent-credentials";
import { useTestConnection } from "@/hooks/use-database";
import {
  useRAGFlowDatasets,
  useCreateDataset,
  useUpdateDataset,
  useDeleteDatasets,
} from "@/hooks/use-ragflow";
import type {
  RAGFlowDataset,
  CreateRAGFlowDatasetRequest,
  UpdateRAGFlowDatasetRequest,
  CreateCredentialRequest,
} from "@/lib/api/types";

function DocumentsTab() {
  const router = useRouter();
  const { data: credentialsData } = useCredentials();
  const [selectedCredentialId, setSelectedCredentialId] = useState<string>("");
  const [createOpen, setCreateOpen] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [editingDataset, setEditingDataset] = useState<RAGFlowDataset | null>(
    null
  );
  const [formData, setFormData] = useState<
    CreateRAGFlowDatasetRequest & { name: string }
  >({
    name: "",
    description: "",
    embedding_model: "",
    chunk_method: "naive",
  });

  const { data: datasetsData, isLoading } = useRAGFlowDatasets(
    selectedCredentialId
  );
  const createDataset = useCreateDataset();
  const updateDataset = useUpdateDataset();
  const deleteDatasets = useDeleteDatasets();

  const ragflowCredentials =
    credentialsData?.filter((c) => c.credential_type === "ragflow") || [];

  useEffect(() => {
    if (!selectedCredentialId && ragflowCredentials.length > 0) {
      setSelectedCredentialId(ragflowCredentials[0].credential_id);
    }
  }, [ragflowCredentials, selectedCredentialId]);

  const handleCreateOpen = () => {
    setFormData({
      name: "",
      description: "",
      embedding_model: "",
      chunk_method: "naive",
    });
    setCreateOpen(true);
  };

  const handleEditOpen = (dataset: RAGFlowDataset) => {
    setEditingDataset(dataset);
    setFormData({
      name: dataset.name,
      description: dataset.description,
      embedding_model: dataset.embedding_model,
      chunk_method: dataset.chunk_method,
    });
    setEditOpen(true);
  };

  const handleCreate = () => {
    if (!selectedCredentialId || !formData.name.trim()) return;

    const req: CreateRAGFlowDatasetRequest = {
      name: formData.name.trim(),
      description: formData.description || undefined,
      embedding_model: formData.embedding_model || undefined,
      chunk_method: formData.chunk_method || undefined,
    };

    createDataset.mutate(
      { credentialId: selectedCredentialId, ...req },
      {
        onSuccess: () => {
          setCreateOpen(false);
          setFormData({
            name: "",
            description: "",
            embedding_model: "",
            chunk_method: "",
          });
        },
      }
    );
  };

  const handleUpdate = () => {
    if (!selectedCredentialId || !editingDataset || !formData.name.trim())
      return;

    const req: UpdateRAGFlowDatasetRequest = {
      name: formData.name.trim(),
      description: formData.description || undefined,
      embedding_model: formData.embedding_model || undefined,
      chunk_method: formData.chunk_method || undefined,
    };

    updateDataset.mutate(
      {
        credentialId: selectedCredentialId,
        datasetId: editingDataset.id,
        ...req,
      },
      {
        onSuccess: () => {
          setEditOpen(false);
          setEditingDataset(null);
        },
      }
    );
  };

  const handleDelete = (dataset: RAGFlowDataset) => {
    if (!selectedCredentialId) return;
    deleteDatasets.mutate({
      credentialId: selectedCredentialId,
      ids: [dataset.id],
    });
  };

  const handleRowClick = (dataset: RAGFlowDataset) => {
    router.push(
      `/knowledge/${dataset.id}?credential_id=${selectedCredentialId}`
    );
  };

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div />
        <Button
          onClick={handleCreateOpen}
          disabled={!selectedCredentialId}
          className="gap-2"
        >
          <Plus className="h-4 w-4" />
          New Knowledge Base
        </Button>
      </div>

      {ragflowCredentials.length === 0 ? (
        <Card className="p-4">
          <div className="text-sm text-muted-foreground p-3 bg-muted/50 rounded-md">
            No knowledge base connection found. Please contact your administrator.
          </div>
        </Card>
      ) : ragflowCredentials.length > 1 ? (
        <Card className="p-4">
          <div className="space-y-2">
            <Label htmlFor="credential-select">Connection</Label>
            <Select value={selectedCredentialId || ""} onValueChange={(val) => setSelectedCredentialId(val || "")}>
              <SelectTrigger id="credential-select">
                <SelectValue placeholder="Select a connection" />
              </SelectTrigger>
              <SelectContent>
                {ragflowCredentials.map((cred) => (
                  <SelectItem key={cred.credential_id} value={cred.credential_id}>
                    {cred.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </Card>
      ) : null}

      {!selectedCredentialId ? (
        <Card className="p-8 text-center">
          <p className="text-muted-foreground">
            Select a RAGFlow credential above to view knowledge bases
          </p>
        </Card>
      ) : isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-16 w-full" />
          ))}
        </div>
      ) : !datasetsData || datasetsData.length === 0 ? (
        <Card className="p-8 text-center">
          <p className="text-muted-foreground">
            No knowledge bases yet. Create one to get started.
          </p>
        </Card>
      ) : (
        <div className="rounded-lg border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Description</TableHead>
                <TableHead>Embedding Model</TableHead>
                <TableHead className="text-center">Documents</TableHead>
                <TableHead className="text-center">Chunks</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {datasetsData.map((dataset) => (
                <TableRow
                  key={dataset.id}
                  className="cursor-pointer hover:bg-muted/50"
                  onClick={() => handleRowClick(dataset)}
                >
                  <TableCell className="font-medium">{dataset.name}</TableCell>
                  <TableCell className="text-sm text-muted-foreground">
                    {dataset.description || "-"}
                  </TableCell>
                  <TableCell className="text-sm">
                    {dataset.embedding_model || "-"}
                  </TableCell>
                  <TableCell className="text-center text-sm">
                    {dataset.document_count}
                  </TableCell>
                  <TableCell className="text-center text-sm">
                    {dataset.chunk_count}
                  </TableCell>
                  <TableCell className="text-sm text-muted-foreground">
                    {formatDate(dataset.create_time)}
                  </TableCell>
                  <TableCell className="text-right">
                    <div className="flex items-center justify-end gap-2">
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={(e) => {
                          e.stopPropagation();
                          handleEditOpen(dataset);
                        }}
                      >
                        <Edit2 className="h-4 w-4" />
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={(e) => {
                          e.stopPropagation();
                          handleDelete(dataset);
                        }}
                        disabled={deleteDatasets.isPending}
                      >
                        {deleteDatasets.isPending ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Trash2 className="h-4 w-4" />
                        )}
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Create Knowledge Base</DialogTitle>
            <DialogDescription>
              Create a new knowledge base to store and organize your documents
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="name">Name *</Label>
              <Input
                id="name"
                placeholder="e.g. Product Documentation"
                value={formData.name}
                onChange={(e) =>
                  setFormData((prev) => ({ ...prev, name: e.target.value }))
                }
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="description">Description</Label>
              <Textarea
                id="description"
                placeholder="Describe what this knowledge base contains"
                value={formData.description || ""}
                onChange={(e) =>
                  setFormData((prev) => ({
                    ...prev,
                    description: e.target.value,
                  }))
                }
                rows={3}
              />
            </div>
            <div className="space-y-2">
              <Label>Embedding Model</Label>
              <Select
                value={formData.embedding_model || "__default__"}
                onValueChange={(val) =>
                  setFormData((prev) => ({ ...prev, embedding_model: val === "__default__" ? "" : val }))
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="__default__">Default (Recommended)</SelectItem>
                  <SelectItem value="nomic-embed-text@ollama-local@Ollama">Nomic Embed Text</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label>Chunk Method</Label>
              <Select
                value={formData.chunk_method || "naive"}
                onValueChange={(val) =>
                  setFormData((prev) => ({ ...prev, chunk_method: val }))
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="w-[420px] **:whitespace-normal">
                  {Object.entries(CHUNK_METHODS).map(([value, m]) => (
                    <SelectItem key={value} value={value} label={m.label} className="items-start py-2">
                      <div>
                        <div className="font-medium">{m.label}</div>
                        <div className="text-[11px] text-muted-foreground leading-tight mt-0.5">{m.hint}</div>
                      </div>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleCreate}
              disabled={!formData.name.trim() || createDataset.isPending}
            >
              {createDataset.isPending && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              Create
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Edit Knowledge Base</DialogTitle>
            <DialogDescription>
              Update the details of your knowledge base
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="edit-name">Name *</Label>
              <Input
                id="edit-name"
                placeholder="e.g. Product Documentation"
                value={formData.name}
                onChange={(e) =>
                  setFormData((prev) => ({ ...prev, name: e.target.value }))
                }
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="edit-description">Description</Label>
              <Textarea
                id="edit-description"
                placeholder="Describe what this knowledge base contains"
                value={formData.description || ""}
                onChange={(e) =>
                  setFormData((prev) => ({
                    ...prev,
                    description: e.target.value,
                  }))
                }
                rows={3}
              />
            </div>
            <div className="space-y-2">
              <Label>Embedding Model</Label>
              <Select
                value={formData.embedding_model || "__default__"}
                onValueChange={(val) =>
                  setFormData((prev) => ({ ...prev, embedding_model: val === "__default__" ? "" : val }))
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="__default__">Default (Recommended)</SelectItem>
                  <SelectItem value="nomic-embed-text@ollama-local@Ollama">Nomic Embed Text</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label>Chunk Method</Label>
              <Select
                value={formData.chunk_method || "naive"}
                onValueChange={(val) =>
                  setFormData((prev) => ({ ...prev, chunk_method: val }))
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="w-[420px] **:whitespace-normal">
                  {Object.entries(CHUNK_METHODS).map(([value, m]) => (
                    <SelectItem key={value} value={value} label={m.label} className="items-start py-2">
                      <div>
                        <div className="font-medium">{m.label}</div>
                        <div className="text-[11px] text-muted-foreground leading-tight mt-0.5">{m.hint}</div>
                      </div>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleUpdate}
              disabled={!formData.name.trim() || updateDataset.isPending}
            >
              {updateDataset.isPending && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              Save
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

const CHUNK_METHODS: Record<string, { label: string; hint: string }> = {
  naive: { label: "General (Recommended)", hint: "Splits by paragraphs with overlap. Best for PDFs, Word docs, and plain text." },
  qa: { label: "Q&A Extraction", hint: "Extracts question-answer pairs using LLM. Ideal for FAQs, support docs, and interview transcripts." },
  manual: { label: "Manual Delimiter", hint: "Splits on a custom delimiter you define. Use when your document has a consistent separator." },
  table: { label: "Table", hint: "Preserves table structure as chunks. Best for spreadsheets, CSVs, and table-heavy PDFs." },
  paper: { label: "Academic Paper", hint: "Recognizes abstract, sections, and references. Use for research papers and journal articles." },
  book: { label: "Book", hint: "Splits by chapters and sections. Best for e-books, manuals, and long-form structured docs." },
  laws: { label: "Legal Document", hint: "Parses articles, clauses, and sections. Use for contracts, regulations, and legal texts." },
  presentation: { label: "Presentation", hint: "One chunk per slide. Use for PowerPoint/PPTX and keynote files." },
  one: { label: "Whole Document", hint: "No splitting — entire file becomes one chunk. Use only for short docs under a few pages." },
  knowledge_graph: { label: "Knowledge Graph", hint: "Extracts entities and relationships via LLM. Best for building structured knowledge from unstructured text." },
  email: { label: "Email", hint: "Parses email headers, body, and threads. Use for .eml files and email exports." },
};

const DB_TYPES = [
  { value: "postgres", label: "PostgreSQL" },
  { value: "mysql", label: "MySQL" },
  { value: "mssql", label: "SQL Server" },
  { value: "oracle", label: "Oracle" },
] as const;

const DEFAULT_PORTS: Record<string, string> = {
  postgres: "5432",
  mysql: "3306",
  mssql: "1433",
  oracle: "1521",
};

function DatabasesTab() {
  const router = useRouter();
  const { data: credentialsData, isLoading } = useCredentials();
  const createCredential = useCreateCredential();
  const deleteCredential = useDeleteCredential();
  const testConnection = useTestConnection();
  const [createOpen, setCreateOpen] = useState(false);
  const [testingId, setTestingId] = useState<string | null>(null);
  const [testResults, setTestResults] = useState<Record<string, "success" | "error">>({});
  const [form, setForm] = useState({
    name: "",
    db_type: "postgres",
    host: "",
    port: "5432",
    database: "",
    username: "",
    password: "",
    ssl_mode: "disable",
  });

  const dbCredentials =
    credentialsData?.filter((c) => c.credential_type === "database") || [];

  const resetForm = () => {
    setForm({
      name: "",
      db_type: "postgres",
      host: "",
      port: "5432",
      database: "",
      username: "",
      password: "",
      ssl_mode: "disable",
    });
  };

  const handleDbTypeChange = (dbType: string) => {
    setForm((prev) => ({
      ...prev,
      db_type: dbType,
      port: DEFAULT_PORTS[dbType] || prev.port,
    }));
  };

  const handleCreate = () => {
    if (!form.name.trim() || !form.host.trim() || !form.database.trim() || !form.username.trim()) return;

    const req: CreateCredentialRequest = {
      name: form.name.trim(),
      credential_type: "database",
      provider: form.db_type,
      secret_data: {
        api_key: form.password,
        base_url: `${form.host}:${form.port}`,
        extra: {
          db_type: form.db_type,
          host: form.host.trim(),
          port: form.port.trim(),
          database: form.database.trim(),
          username: form.username.trim(),
          ssl_mode: form.ssl_mode,
        },
      },
    };

    createCredential.mutate(req, {
      onSuccess: () => {
        setCreateOpen(false);
        resetForm();
      },
    });
  };

  const handleTest = (credentialId: string) => {
    setTestingId(credentialId);
    setTestResults((prev) => {
      const next = { ...prev };
      delete next[credentialId];
      return next;
    });
    testConnection.mutate(credentialId, {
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
    <div className="space-y-4">
      <div className="flex justify-end">
        <Button
          className="gap-2"
          onClick={() => {
            resetForm();
            setCreateOpen(true);
          }}
        >
          <Plus className="h-4 w-4" />
          New Connection
        </Button>
      </div>

      {isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-20 w-full" />
          ))}
        </div>
      ) : dbCredentials.length === 0 ? (
        <Card className="p-8 text-center">
          <Server className="h-10 w-10 mx-auto text-muted-foreground mb-3" />
          <p className="text-muted-foreground">
            No database connections yet. Click &quot;New Connection&quot; to add one.
          </p>
        </Card>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {dbCredentials.map((cred) => (
            <Card
              key={cred.credential_id}
              className="p-4 cursor-pointer hover:bg-muted/50 transition-colors"
              onClick={() => router.push(`/knowledge/database/${cred.credential_id}`)}
            >
              <div className="flex items-start gap-3">
                <div className="rounded-md bg-primary/10 p-2">
                  <Server className="h-5 w-5 text-primary" />
                </div>
                <div className="flex-1 min-w-0">
                  <p className="font-medium truncate">{cred.name}</p>
                  <p className="text-xs text-muted-foreground mt-0.5">
                    {cred.extra?.db_type ? String(cred.extra.db_type).toUpperCase() : "Database"}
                    {cred.extra?.host ? ` — ${String(cred.extra.host)}` : ""}
                  </p>
                  <div className="flex items-center gap-2 mt-2">
                    {testResults[cred.credential_id] === "success" && (
                      <Badge className="text-[10px] bg-green-500/10 text-green-600 border-green-200">
                        Connected
                      </Badge>
                    )}
                    {testResults[cred.credential_id] === "error" && (
                      <Badge variant="destructive" className="text-[10px]">
                        Failed
                      </Badge>
                    )}
                  </div>
                </div>
              </div>
              <div className="flex items-center gap-1.5 mt-3 pt-3 border-t">
                <Button
                  size="sm"
                  variant="outline"
                  className="text-xs h-7"
                  onClick={(e) => {
                    e.stopPropagation();
                    handleTest(cred.credential_id);
                  }}
                  disabled={testingId === cred.credential_id}
                >
                  {testingId === cred.credential_id ? (
                    <Loader2 className="mr-1 h-3 w-3 animate-spin" />
                  ) : null}
                  Test
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  className="text-xs h-7 ml-auto text-destructive hover:text-destructive"
                  onClick={(e) => {
                    e.stopPropagation();
                    deleteCredential.mutate(cred.credential_id);
                  }}
                  disabled={deleteCredential.isPending}
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </Button>
              </div>
            </Card>
          ))}
        </div>
      )}

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>New Database Connection</DialogTitle>
            <DialogDescription>
              Connect to a PostgreSQL, MySQL, SQL Server, or Oracle database.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-1.5">
              <Label>Connection Name *</Label>
              <Input
                placeholder="e.g. Production CRM Database"
                value={form.name}
                onChange={(e) => setForm((p) => ({ ...p, name: e.target.value }))}
              />
            </div>
            <div className="space-y-1.5">
              <Label>Database Type</Label>
              <Select value={form.db_type} onValueChange={(v) => v && handleDbTypeChange(v)}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {DB_TYPES.map((t) => (
                    <SelectItem key={t.value} value={t.value}>
                      {t.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-3 gap-3">
              <div className="col-span-2 space-y-1.5">
                <Label>Host *</Label>
                <Input
                  placeholder="db.example.com"
                  value={form.host}
                  onChange={(e) => setForm((p) => ({ ...p, host: e.target.value }))}
                />
              </div>
              <div className="space-y-1.5">
                <Label>Port</Label>
                <Input
                  placeholder={DEFAULT_PORTS[form.db_type]}
                  value={form.port}
                  onChange={(e) => setForm((p) => ({ ...p, port: e.target.value }))}
                />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label>Database Name *</Label>
              <Input
                placeholder="my_database"
                value={form.database}
                onChange={(e) => setForm((p) => ({ ...p, database: e.target.value }))}
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>Username *</Label>
                <Input
                  placeholder="db_user"
                  value={form.username}
                  onChange={(e) => setForm((p) => ({ ...p, username: e.target.value }))}
                />
              </div>
              <div className="space-y-1.5">
                <Label>Password</Label>
                <Input
                  type="password"
                  placeholder="••••••••"
                  value={form.password}
                  onChange={(e) => setForm((p) => ({ ...p, password: e.target.value }))}
                />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label>SSL Mode</Label>
              <Select value={form.ssl_mode} onValueChange={(v) => v && setForm((p) => ({ ...p, ssl_mode: v }))}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="disable">Disable</SelectItem>
                  <SelectItem value="require">Require</SelectItem>
                  <SelectItem value="verify-ca">Verify CA</SelectItem>
                  <SelectItem value="verify-full">Verify Full</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleCreate}
              disabled={
                !form.name.trim() ||
                !form.host.trim() ||
                !form.database.trim() ||
                !form.username.trim() ||
                createCredential.isPending
              }
            >
              {createCredential.isPending && (
                <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
              )}
              Connect
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default function KnowledgePage() {
  return (
    <div className="space-y-6">
      <p className="text-sm text-muted-foreground">
        Manage documents and database connections for your agents
      </p>

      <Tabs defaultValue="documents">
        <TabsList>
          <TabsTrigger value="documents">Documents</TabsTrigger>
          <TabsTrigger value="databases">Databases</TabsTrigger>
        </TabsList>
        <TabsContent value="documents">
          <DocumentsTab />
        </TabsContent>
        <TabsContent value="databases">
          <DatabasesTab />
        </TabsContent>
      </Tabs>
    </div>
  );
}
