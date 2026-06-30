"use client";

import { useState } from "react";
import { useParams, useRouter } from "next/navigation";
import {
  ArrowLeft,
  Play,
  Loader2,
  ThumbsUp,
  ThumbsDown,
  Clock,
  ChevronRight,
  ChevronDown,
  Plus,
  Edit2,
  Trash2,
  Sparkles,
  Save,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { ScrollArea } from "@/components/ui/scroll-area";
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
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { useCredential } from "@/hooks/use-agent-credentials";
import {
  useDatabaseSchema,
  useTestConnection,
  useDatabaseQuery,
  useTextToSQL,
  useSaveGeneratedQuery,
  useSavedQueries,
  useCreateSavedQuery,
  useUpdateSavedQuery,
  useDeleteSavedQuery,
  useExecuteSavedQuery,
  useQueryHistory,
  useSubmitFeedback,
  useFeedbackStats,
} from "@/hooks/use-database";
import type { DatabaseTableSchema, SavedQuery } from "@/lib/api/types";

function SchemaTree({ tables }: { tables: DatabaseTableSchema[] }) {
  const [expanded, setExpanded] = useState<Set<string>>(new Set());

  const toggle = (name: string) => {
    setExpanded((prev) => {
      const next = new Set(prev);
      if (next.has(name)) next.delete(name);
      else next.add(name);
      return next;
    });
  };

  return (
    <div className="space-y-1">
      {tables.map((table) => (
        <div key={table.name}>
          <button
            className="flex items-center gap-1.5 w-full text-left px-2 py-1 rounded hover:bg-muted text-sm"
            onClick={() => toggle(table.name)}
          >
            {expanded.has(table.name) ? (
              <ChevronDown className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            ) : (
              <ChevronRight className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            )}
            <span className="font-medium">{table.name}</span>
            <span className="text-xs text-muted-foreground ml-auto">
              {table.columns.length} cols
            </span>
          </button>
          {expanded.has(table.name) && (
            <div className="ml-6 space-y-0.5 mb-1">
              {table.columns.map((col) => (
                <div
                  key={col.name}
                  className="flex items-center gap-2 px-2 py-0.5 text-xs text-muted-foreground"
                >
                  <span className="font-mono">{col.name}</span>
                  <span className="text-[10px] opacity-70">{col.type}</span>
                  {col.nullable && (
                    <span className="text-[10px] opacity-50">nullable</span>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      ))}
    </div>
  );
}

function ResultsTable({
  columns,
  rows,
  rowCount,
  executionMs,
}: {
  columns: string[];
  rows: Record<string, unknown>[];
  rowCount: number;
  executionMs: number;
}) {
  return (
    <div className="space-y-2">
      <div className="flex items-center gap-3 text-xs text-muted-foreground">
        <span>{rowCount} row{rowCount !== 1 ? "s" : ""}</span>
        <span>{executionMs}ms</span>
      </div>
      <div className="rounded-lg border overflow-x-auto max-h-80">
        <Table>
          <TableHeader>
            <TableRow>
              {columns.map((col) => (
                <TableHead key={col} className="text-xs whitespace-nowrap">
                  {col}
                </TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((row, i) => (
              <TableRow key={i}>
                {columns.map((col) => (
                  <TableCell key={col} className="text-xs font-mono whitespace-nowrap">
                    {row[col] == null ? (
                      <span className="text-muted-foreground italic">null</span>
                    ) : (
                      String(row[col])
                    )}
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}

function QueryRunner({ credentialId }: { credentialId: string }) {
  const [sql, setSql] = useState("");
  const query = useDatabaseQuery();

  const handleRun = () => {
    if (!sql.trim()) return;
    query.mutate({ credentialId, sql: sql.trim() });
  };

  return (
    <div className="space-y-3">
      <Textarea
        placeholder="SELECT * FROM users LIMIT 10"
        value={sql}
        onChange={(e) => setSql(e.target.value)}
        className="font-mono text-sm min-h-[120px]"
        onKeyDown={(e) => {
          if ((e.metaKey || e.ctrlKey) && e.key === "Enter") handleRun();
        }}
      />
      <div className="flex items-center gap-2">
        <Button
          size="sm"
          onClick={handleRun}
          disabled={!sql.trim() || query.isPending}
        >
          {query.isPending ? (
            <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
          ) : (
            <Play className="mr-1.5 h-3.5 w-3.5" />
          )}
          Run Query
        </Button>
        <span className="text-xs text-muted-foreground">Cmd+Enter</span>
      </div>
      {query.isError && (
        <div className="text-sm text-destructive bg-destructive/10 rounded-md p-3">
          {(query.error as Error).message}
        </div>
      )}
      {query.data && (
        <ResultsTable
          columns={query.data.columns}
          rows={query.data.rows}
          rowCount={query.data.row_count}
          executionMs={query.data.execution_ms}
        />
      )}
    </div>
  );
}

function TextToSQLRunner({ credentialId }: { credentialId: string }) {
  const [question, setQuestion] = useState("");
  const textToSql = useTextToSQL();
  const saveMutation = useSaveGeneratedQuery();
  const feedbackMutation = useSubmitFeedback();
  const [saveOpen, setSaveOpen] = useState(false);
  const [saveName, setSaveName] = useState("");
  const [saveDesc, setSaveDesc] = useState("");

  const handleAsk = () => {
    if (!question.trim()) return;
    textToSql.mutate({ credentialId, question: question.trim() });
  };

  const handleFeedback = (rating: "good" | "bad") => {
    if (!textToSql.data) return;
    feedbackMutation.mutate({
      historyId: textToSql.data.history_id,
      rating,
      credentialId,
    });
  };

  const handleSave = () => {
    if (!textToSql.data || !saveName.trim()) return;
    saveMutation.mutate(
      {
        historyId: textToSql.data.history_id,
        name: saveName.trim(),
        description: saveDesc.trim(),
        credentialId,
      },
      { onSuccess: () => setSaveOpen(false) }
    );
  };

  return (
    <div className="space-y-3">
      <div className="flex gap-2">
        <Input
          placeholder="e.g. Show me the top 10 customers by revenue"
          value={question}
          onChange={(e) => setQuestion(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") handleAsk();
          }}
        />
        <Button
          size="sm"
          onClick={handleAsk}
          disabled={!question.trim() || textToSql.isPending}
        >
          {textToSql.isPending ? (
            <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
          ) : (
            <Sparkles className="mr-1.5 h-3.5 w-3.5" />
          )}
          Ask
        </Button>
      </div>

      {textToSql.isError && (
        <div className="text-sm text-destructive bg-destructive/10 rounded-md p-3">
          {(textToSql.error as Error).message}
        </div>
      )}

      {textToSql.data && (
        <div className="space-y-3">
          <div className="space-y-1">
            <Label className="text-xs text-muted-foreground">Generated SQL</Label>
            <pre className="bg-muted rounded-md p-3 text-xs font-mono overflow-x-auto">
              {textToSql.data.generated_sql}
            </pre>
          </div>

          <div className="flex items-center gap-2">
            <Button
              size="sm"
              variant={feedbackMutation.data !== undefined ? "outline" : "outline"}
              onClick={() => handleFeedback("good")}
              disabled={feedbackMutation.isPending}
            >
              <ThumbsUp className="mr-1 h-3.5 w-3.5" />
              Good
            </Button>
            <Button
              size="sm"
              variant="outline"
              onClick={() => handleFeedback("bad")}
              disabled={feedbackMutation.isPending}
            >
              <ThumbsDown className="mr-1 h-3.5 w-3.5" />
              Bad
            </Button>
            <Button
              size="sm"
              variant="outline"
              onClick={() => {
                setSaveName("");
                setSaveDesc("");
                setSaveOpen(true);
              }}
            >
              <Save className="mr-1 h-3.5 w-3.5" />
              Save Query
            </Button>
          </div>

          <ResultsTable
            columns={textToSql.data.columns}
            rows={textToSql.data.rows}
            rowCount={textToSql.data.row_count}
            executionMs={textToSql.data.execution_ms}
          />
        </div>
      )}

      <Dialog open={saveOpen} onOpenChange={setSaveOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Save Generated Query</DialogTitle>
            <DialogDescription>
              Save this query for reuse
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-3">
            <div className="space-y-1.5">
              <Label>Name *</Label>
              <Input
                value={saveName}
                onChange={(e) => setSaveName(e.target.value)}
                placeholder="e.g. Top customers by revenue"
              />
            </div>
            <div className="space-y-1.5">
              <Label>Description</Label>
              <Textarea
                value={saveDesc}
                onChange={(e) => setSaveDesc(e.target.value)}
                placeholder="Describe what this query does"
                rows={2}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setSaveOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleSave}
              disabled={!saveName.trim() || saveMutation.isPending}
            >
              {saveMutation.isPending && (
                <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
              )}
              Save
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

function SavedQueriesPanel({ credentialId }: { credentialId: string }) {
  const { data: queries, isLoading } = useSavedQueries(credentialId);
  const createMutation = useCreateSavedQuery();
  const updateMutation = useUpdateSavedQuery();
  const deleteMutation = useDeleteSavedQuery();
  const executeMutation = useExecuteSavedQuery();
  const [createOpen, setCreateOpen] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [editingQuery, setEditingQuery] = useState<SavedQuery | null>(null);
  const [form, setForm] = useState({ name: "", description: "", sqlTemplate: "" });

  const handleCreate = () => {
    if (!form.name.trim() || !form.sqlTemplate.trim()) return;
    createMutation.mutate(
      {
        credentialId,
        name: form.name.trim(),
        description: form.description.trim(),
        sqlTemplate: form.sqlTemplate.trim(),
      },
      { onSuccess: () => setCreateOpen(false) }
    );
  };

  const handleUpdate = () => {
    if (!editingQuery || !form.name.trim() || !form.sqlTemplate.trim()) return;
    updateMutation.mutate(
      {
        id: editingQuery.id,
        name: form.name.trim(),
        description: form.description.trim(),
        sqlTemplate: form.sqlTemplate.trim(),
        credentialId,
      },
      {
        onSuccess: () => {
          setEditOpen(false);
          setEditingQuery(null);
        },
      }
    );
  };

  const handleRun = (q: SavedQuery) => {
    executeMutation.mutate({ id: q.id, credentialId });
  };

  if (isLoading) {
    return (
      <div className="space-y-3">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton key={i} className="h-16 w-full" />
        ))}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-end">
        <Button
          size="sm"
          onClick={() => {
            setForm({ name: "", description: "", sqlTemplate: "" });
            setCreateOpen(true);
          }}
        >
          <Plus className="mr-1.5 h-3.5 w-3.5" />
          New Saved Query
        </Button>
      </div>

      {!queries || queries.length === 0 ? (
        <Card className="p-6 text-center">
          <p className="text-sm text-muted-foreground">No saved queries yet.</p>
        </Card>
      ) : (
        <div className="space-y-2">
          {queries.map((q) => (
            <Card key={q.id} className="p-3">
              <div className="flex items-start justify-between gap-3">
                <div className="flex-1 min-w-0">
                  <p className="font-medium text-sm">{q.name}</p>
                  {q.description && (
                    <p className="text-xs text-muted-foreground mt-0.5">
                      {q.description}
                    </p>
                  )}
                  <pre className="text-[11px] font-mono text-muted-foreground mt-1 truncate">
                    {q.sql_template}
                  </pre>
                </div>
                <div className="flex items-center gap-1 shrink-0">
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() => handleRun(q)}
                    disabled={executeMutation.isPending}
                  >
                    <Play className="h-3.5 w-3.5" />
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() => {
                      setEditingQuery(q);
                      setForm({
                        name: q.name,
                        description: q.description,
                        sqlTemplate: q.sql_template,
                      });
                      setEditOpen(true);
                    }}
                  >
                    <Edit2 className="h-3.5 w-3.5" />
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() =>
                      deleteMutation.mutate({ id: q.id, credentialId })
                    }
                    disabled={deleteMutation.isPending}
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
            </Card>
          ))}
        </div>
      )}

      {executeMutation.data && (
        <ResultsTable
          columns={executeMutation.data.columns}
          rows={executeMutation.data.rows}
          rowCount={executeMutation.data.row_count}
          executionMs={executeMutation.data.execution_ms}
        />
      )}

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Create Saved Query</DialogTitle>
          </DialogHeader>
          <div className="space-y-3">
            <div className="space-y-1.5">
              <Label>Name *</Label>
              <Input
                value={form.name}
                onChange={(e) => setForm((p) => ({ ...p, name: e.target.value }))}
              />
            </div>
            <div className="space-y-1.5">
              <Label>Description</Label>
              <Textarea
                value={form.description}
                onChange={(e) => setForm((p) => ({ ...p, description: e.target.value }))}
                rows={2}
              />
            </div>
            <div className="space-y-1.5">
              <Label>SQL *</Label>
              <Textarea
                value={form.sqlTemplate}
                onChange={(e) => setForm((p) => ({ ...p, sqlTemplate: e.target.value }))}
                className="font-mono text-sm"
                rows={4}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleCreate}
              disabled={!form.name.trim() || !form.sqlTemplate.trim() || createMutation.isPending}
            >
              {createMutation.isPending && (
                <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
              )}
              Create
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Edit Saved Query</DialogTitle>
          </DialogHeader>
          <div className="space-y-3">
            <div className="space-y-1.5">
              <Label>Name *</Label>
              <Input
                value={form.name}
                onChange={(e) => setForm((p) => ({ ...p, name: e.target.value }))}
              />
            </div>
            <div className="space-y-1.5">
              <Label>Description</Label>
              <Textarea
                value={form.description}
                onChange={(e) => setForm((p) => ({ ...p, description: e.target.value }))}
                rows={2}
              />
            </div>
            <div className="space-y-1.5">
              <Label>SQL *</Label>
              <Textarea
                value={form.sqlTemplate}
                onChange={(e) => setForm((p) => ({ ...p, sqlTemplate: e.target.value }))}
                className="font-mono text-sm"
                rows={4}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleUpdate}
              disabled={!form.name.trim() || !form.sqlTemplate.trim() || updateMutation.isPending}
            >
              {updateMutation.isPending && (
                <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
              )}
              Save
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

function HistoryPanel({ credentialId }: { credentialId: string }) {
  const { data: history, isLoading } = useQueryHistory(credentialId);

  if (isLoading) {
    return (
      <div className="space-y-3">
        {Array.from({ length: 5 }).map((_, i) => (
          <Skeleton key={i} className="h-12 w-full" />
        ))}
      </div>
    );
  }

  if (!history || history.length === 0) {
    return (
      <Card className="p-6 text-center">
        <p className="text-sm text-muted-foreground">No query history yet.</p>
      </Card>
    );
  }

  const sourceLabels: Record<string, string> = {
    manual: "Manual",
    text_to_sql: "Text-to-SQL",
    saved_query: "Saved Query",
  };

  return (
    <div className="rounded-lg border overflow-hidden">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-[100px]">Source</TableHead>
            <TableHead>Query</TableHead>
            <TableHead className="text-right w-[80px]">Rows</TableHead>
            <TableHead className="text-right w-[80px]">Time</TableHead>
            <TableHead className="text-center w-[80px]">Rating</TableHead>
            <TableHead className="w-[140px]">When</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {history.map((entry) => (
            <TableRow key={entry.id}>
              <TableCell>
                <Badge variant="outline" className="text-[10px]">
                  {sourceLabels[entry.source] ?? entry.source}
                </Badge>
              </TableCell>
              <TableCell className="max-w-xs">
                {entry.natural_query && (
                  <p className="text-xs text-muted-foreground mb-0.5 truncate">
                    {entry.natural_query}
                  </p>
                )}
                <p className="text-xs font-mono truncate">
                  {entry.generated_sql}
                </p>
              </TableCell>
              <TableCell className="text-right text-xs">
                {entry.status === "error" ? (
                  <Badge variant="destructive" className="text-[10px]">Error</Badge>
                ) : (
                  entry.row_count
                )}
              </TableCell>
              <TableCell className="text-right text-xs text-muted-foreground">
                {entry.execution_ms}ms
              </TableCell>
              <TableCell className="text-center">
                {entry.feedback ? (
                  entry.feedback.rating === "good" ? (
                    <ThumbsUp className="h-3.5 w-3.5 mx-auto text-green-500" />
                  ) : (
                    <ThumbsDown className="h-3.5 w-3.5 mx-auto text-red-500" />
                  )
                ) : (
                  <span className="text-xs text-muted-foreground">—</span>
                )}
              </TableCell>
              <TableCell className="text-xs text-muted-foreground">
                <div className="flex items-center gap-1">
                  <Clock className="h-3 w-3" />
                  {new Date(entry.created_at).toLocaleString("en-US", {
                    month: "short",
                    day: "numeric",
                    hour: "numeric",
                    minute: "2-digit",
                  })}
                </div>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}

function StatsPanel({ credentialId }: { credentialId: string }) {
  const { data: stats, isLoading } = useFeedbackStats(credentialId);

  if (isLoading) {
    return (
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton key={i} className="h-24 w-full" />
        ))}
      </div>
    );
  }

  if (!stats) {
    return (
      <Card className="p-6 text-center">
        <p className="text-sm text-muted-foreground">No stats available yet.</p>
      </Card>
    );
  }

  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <Card className="p-4">
        <p className="text-xs text-muted-foreground">Total Queries</p>
        <p className="text-2xl font-bold mt-1">{stats.total_queries}</p>
      </Card>
      <Card className="p-4">
        <p className="text-xs text-muted-foreground">Accuracy Rate</p>
        <p className="text-2xl font-bold mt-1">
          {stats.rated_queries > 0
            ? `${Math.round(stats.accuracy_rate * 100)}%`
            : "N/A"}
        </p>
        <p className="text-[10px] text-muted-foreground mt-0.5">
          {stats.good_count} good / {stats.rated_queries} rated
        </p>
      </Card>
      <Card className="p-4">
        <p className="text-xs text-muted-foreground">Text-to-SQL</p>
        <p className="text-2xl font-bold mt-1">{stats.text_to_sql_total}</p>
        <p className="text-[10px] text-muted-foreground mt-0.5">
          {stats.text_to_sql_good} rated good
        </p>
      </Card>
      <Card className="p-4">
        <p className="text-xs text-muted-foreground">Feedback</p>
        <div className="flex items-center gap-3 mt-1">
          <div className="flex items-center gap-1">
            <ThumbsUp className="h-4 w-4 text-green-500" />
            <span className="text-lg font-bold">{stats.good_count}</span>
          </div>
          <div className="flex items-center gap-1">
            <ThumbsDown className="h-4 w-4 text-red-500" />
            <span className="text-lg font-bold">{stats.bad_count}</span>
          </div>
        </div>
      </Card>
    </div>
  );
}

export default function DatabaseDetailPage() {
  const params = useParams();
  const router = useRouter();
  const credentialId = params.credential_id as string;
  const { data: credential } = useCredential(credentialId);
  const { data: schema, isLoading: schemaLoading } = useDatabaseSchema(credentialId);
  const testConn = useTestConnection();

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-3">
        <Button
          variant="ghost"
          size="sm"
          onClick={() => router.push("/knowledge")}
        >
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <div className="flex-1">
          <h1 className="text-xl font-semibold tracking-tight">
            {credential?.name ?? "Database"}
          </h1>
          {credential?.extra?.db_type && (
            <p className="text-xs text-muted-foreground">
              {String(credential.extra.db_type).toUpperCase()}
              {credential.extra.host ? ` — ${String(credential.extra.host)}` : ""}
            </p>
          )}
        </div>
        <Button
          variant="outline"
          size="sm"
          onClick={() => testConn.mutate(credentialId)}
          disabled={testConn.isPending}
        >
          {testConn.isPending && (
            <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
          )}
          Test Connection
        </Button>
        {testConn.isSuccess && (
          <Badge className="bg-green-500/10 text-green-600 border-green-200">
            Connected
          </Badge>
        )}
        {testConn.isError && (
          <Badge variant="destructive">Connection Failed</Badge>
        )}
      </div>

      <div className="flex gap-6">
        <div className="w-56 shrink-0">
          <div className="sticky top-4">
            <h3 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-2">
              Schema
            </h3>
            {schemaLoading ? (
              <div className="space-y-2">
                {Array.from({ length: 5 }).map((_, i) => (
                  <Skeleton key={i} className="h-6 w-full" />
                ))}
              </div>
            ) : schema && schema.length > 0 ? (
              <ScrollArea className="max-h-[calc(100vh-160px)]">
                <SchemaTree tables={schema} />
              </ScrollArea>
            ) : (
              <p className="text-xs text-muted-foreground">No tables found.</p>
            )}
          </div>
        </div>

        <div className="flex-1 min-w-0">
          <Tabs defaultValue="query">
            <TabsList>
              <TabsTrigger value="query">SQL Query</TabsTrigger>
              <TabsTrigger value="text-to-sql">Text-to-SQL</TabsTrigger>
              <TabsTrigger value="saved">Saved Queries</TabsTrigger>
              <TabsTrigger value="history">History</TabsTrigger>
              <TabsTrigger value="stats">Stats</TabsTrigger>
            </TabsList>
            <TabsContent value="query">
              <QueryRunner credentialId={credentialId} />
            </TabsContent>
            <TabsContent value="text-to-sql">
              <TextToSQLRunner credentialId={credentialId} />
            </TabsContent>
            <TabsContent value="saved">
              <SavedQueriesPanel credentialId={credentialId} />
            </TabsContent>
            <TabsContent value="history">
              <HistoryPanel credentialId={credentialId} />
            </TabsContent>
            <TabsContent value="stats">
              <StatsPanel credentialId={credentialId} />
            </TabsContent>
          </Tabs>
        </div>
      </div>
    </div>
  );
}
