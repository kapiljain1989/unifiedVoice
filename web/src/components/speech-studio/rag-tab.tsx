"use client";

import { useState, useEffect } from "react";
import { Search, Loader2, FileText, ChevronDown, ChevronUp } from "lucide-react";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Label } from "@/components/ui/label";
import { useCredentials } from "@/hooks/use-agent-credentials";
import { useRAGFlowDatasets, useRetrieveChunks } from "@/hooks/use-ragflow";
import type { RetrievedChunk } from "@/lib/api/types";

const LOCAL_RERANKER_ID = "BAAI/bge-reranker-v2-m3@default@HuggingFace";

function scoreColor(score: number): "default" | "secondary" | "destructive" | "outline" {
  if (score >= 0.8) return "default";
  if (score >= 0.5) return "secondary";
  return "outline";
}

function ChunkCard({ chunk, index }: { chunk: RetrievedChunk; index: number }) {
  const [expanded, setExpanded] = useState(false);
  const isLong = chunk.content.length > 300;

  return (
    <Card>
      <CardContent className="pt-4 space-y-2">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <Badge variant={scoreColor(chunk.similarity)}>
              {(chunk.similarity * 100).toFixed(1)}%
            </Badge>
            <span className="text-sm text-muted-foreground flex items-center gap-1">
              <FileText className="h-3 w-3" />
              {chunk.document_keyword}
              {chunk.page > 0 && ` (p.${chunk.page})`}
            </span>
          </div>
          <span className="text-xs text-muted-foreground">#{index + 1}</span>
        </div>
        <p className="text-sm whitespace-pre-wrap">
          {isLong && !expanded
            ? chunk.content.slice(0, 300) + "..."
            : chunk.content}
        </p>
        {isLong && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setExpanded(!expanded)}
            className="h-6 text-xs"
          >
            {expanded ? (
              <>
                <ChevronUp className="h-3 w-3 mr-1" /> Show less
              </>
            ) : (
              <>
                <ChevronDown className="h-3 w-3 mr-1" /> Show more
              </>
            )}
          </Button>
        )}
      </CardContent>
    </Card>
  );
}

export function RAGTab() {
  const [credentialId, setCredentialId] = useState("");
  const [datasetId, setDatasetId] = useState("");
  const [question, setQuestion] = useState("");
  const [topK, setTopK] = useState(5);
  const [similarityThreshold, setSimilarityThreshold] = useState(0.2);
  const [rerankMode, setRerankMode] = useState<"local" | "custom" | "none">("local");
  const [customRerankId, setCustomRerankId] = useState("");

  const { data: credentialsData, isLoading: credLoading } = useCredentials();
  const ragflowCredentials =
    credentialsData?.filter((c) => c.credential_type === "ragflow") || [];

  const { data: datasets, isLoading: datasetsLoading } =
    useRAGFlowDatasets(credentialId);
  const retrieve = useRetrieveChunks();

  useEffect(() => {
    if (!credentialId && ragflowCredentials.length > 0) {
      setCredentialId(ragflowCredentials[0].credential_id);
    }
  }, [ragflowCredentials, credentialId]);

  useEffect(() => {
    setDatasetId("");
  }, [credentialId]);

  const resolvedRerankId =
    rerankMode === "local"
      ? LOCAL_RERANKER_ID
      : rerankMode === "custom"
        ? customRerankId
        : "";

  const handleSearch = () => {
    if (!question.trim() || !credentialId || !datasetId) return;
    retrieve.mutate({
      credentialId,
      datasetId,
      question: question.trim(),
      topK,
      similarityThreshold,
      rerankId: resolvedRerankId,
    });
  };

  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <Card className="lg:col-span-1">
        <CardHeader>
          <CardTitle className="text-lg">RAG Retrieval</CardTitle>
          <CardDescription>
            Test knowledge base search against your datasets
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            <Label>RAGFlow Credential</Label>
            {credLoading ? (
              <Skeleton className="h-10 w-full" />
            ) : ragflowCredentials.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                No RAGFlow credentials configured. Add one in Settings &gt;
                Credentials.
              </p>
            ) : (
              <Select value={credentialId} onValueChange={(v) => setCredentialId(v ?? "")}>
                <SelectTrigger>
                  <SelectValue placeholder="Select credential" />
                </SelectTrigger>
                <SelectContent>
                  {ragflowCredentials.map((c) => (
                    <SelectItem key={c.credential_id} value={c.credential_id}>
                      {c.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          </div>

          <div className="space-y-2">
            <Label>Dataset</Label>
            {datasetsLoading ? (
              <Skeleton className="h-10 w-full" />
            ) : !credentialId ? (
              <p className="text-sm text-muted-foreground">
                Select a credential first
              </p>
            ) : datasets && datasets.length > 0 ? (
              <Select value={datasetId} onValueChange={(v) => setDatasetId(v ?? "")}>
                <SelectTrigger>
                  <SelectValue placeholder="Select dataset" />
                </SelectTrigger>
                <SelectContent>
                  {datasets.map((d) => (
                    <SelectItem key={d.id} value={d.id}>
                      {d.name}{" "}
                      <span className="text-muted-foreground">
                        ({d.chunk_count} chunks)
                      </span>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            ) : (
              <p className="text-sm text-muted-foreground">
                No datasets found for this credential
              </p>
            )}
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-2">
              <Label>Top K</Label>
              <Input
                type="number"
                min={1}
                max={50}
                value={topK}
                onChange={(e) => setTopK(Number(e.target.value) || 5)}
              />
            </div>
            <div className="space-y-2">
              <Label>Threshold</Label>
              <Input
                type="number"
                min={0}
                max={1}
                step={0.1}
                value={similarityThreshold}
                onChange={(e) =>
                  setSimilarityThreshold(Number(e.target.value) || 0.2)
                }
              />
            </div>
          </div>

          <div className="space-y-2">
            <Label>Reranking</Label>
            <Select value={rerankMode} onValueChange={(v) => setRerankMode(v as "local" | "custom" | "none")}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="local">Local (BGE Reranker v2)</SelectItem>
                <SelectItem value="custom">Custom API Model</SelectItem>
                <SelectItem value="none">None</SelectItem>
              </SelectContent>
            </Select>
            {rerankMode === "custom" && (
              <Input
                placeholder="model_name@instance@provider"
                value={customRerankId}
                onChange={(e) => setCustomRerankId(e.target.value)}
              />
            )}
          </div>

          <div className="space-y-2">
            <Label>Question</Label>
            <Textarea
              placeholder="Type your question to search the knowledge base..."
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              rows={4}
              onKeyDown={(e) => {
                if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                  handleSearch();
                }
              }}
            />
            <p className="text-xs text-muted-foreground text-right">
              {question.length} characters
            </p>
          </div>

          <Button
            onClick={handleSearch}
            disabled={
              !question.trim() ||
              !credentialId ||
              !datasetId ||
              retrieve.isPending
            }
            className="w-full"
          >
            {retrieve.isPending ? (
              <Loader2 className="h-4 w-4 mr-2 animate-spin" />
            ) : (
              <Search className="h-4 w-4 mr-2" />
            )}
            Search
          </Button>
        </CardContent>
      </Card>

      <Card className="lg:col-span-2">
        <CardHeader>
          <CardTitle className="text-lg">Results</CardTitle>
          <CardDescription>
            {retrieve.data
              ? `${retrieve.data.chunks?.length || 0} chunks retrieved`
              : "Run a search to see results"}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {retrieve.isPending && (
            <div className="space-y-4">
              <Skeleton className="h-24 w-full" />
              <Skeleton className="h-24 w-full" />
              <Skeleton className="h-24 w-full" />
            </div>
          )}

          {retrieve.isError && (
            <div className="text-sm text-destructive p-4 bg-destructive/10 rounded-md">
              {retrieve.error?.message || "Retrieval failed"}
            </div>
          )}

          {retrieve.data && (
            <div className="space-y-3">
              {retrieve.data.chunks && retrieve.data.chunks.length > 0 ? (
                retrieve.data.chunks.map((chunk, i) => (
                  <ChunkCard key={i} chunk={chunk} index={i} />
                ))
              ) : (
                <p className="text-sm text-muted-foreground text-center py-8">
                  No matching chunks found. Try a different question or lower
                  the similarity threshold.
                </p>
              )}
            </div>
          )}

          {!retrieve.data && !retrieve.isPending && !retrieve.isError && (
            <p className="text-sm text-muted-foreground text-center py-8">
              Select a credential and dataset, enter a question, then click
              Search.
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
