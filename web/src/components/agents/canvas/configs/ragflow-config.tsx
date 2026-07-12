"use client";

import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { ConfigInput, CredentialPicker } from "./shared";
import { useRAGFlowDatasets, useRAGFlowChats } from "@/hooks/use-ragflow";

const LOCAL_RERANKER_ID = "BAAI/bge-reranker-v2-m3@default@HuggingFace";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

function rerankModeFromConfig(rerankId: string): "local" | "custom" | "none" {
  if (!rerankId) return "none";
  if (rerankId === LOCAL_RERANKER_ID) return "local";
  return "custom";
}

export function RAGFlowConfig({ config, onChange }: Props) {
  const credentialId = (config.credential_id as string) ?? "";
  const datasetId = (config.dataset_id as string) ?? "";
  const chatId = (config.chat_id as string) ?? "";
  const fetchMode = (config.fetch_mode as string) ?? "search";
  const rerankId = String(config.rerank_id ?? "");
  const rerankMode = rerankModeFromConfig(rerankId);

  const { data: datasets, isLoading: datasetsLoading } =
    useRAGFlowDatasets(credentialId);
  const { data: chats, isLoading: chatsLoading } =
    useRAGFlowChats(credentialId);

  return (
    <div className="space-y-3">
      <CredentialPicker
        value={credentialId}
        onChange={(v) =>
          onChange({ credential_id: v, dataset_id: "", chat_id: "" })
        }
        typeFilter="ragflow"
      />

      <div className="space-y-1">
        <Label className="text-xs">Knowledge Base</Label>
        <Select
          value={datasetId}
          onValueChange={(v) => onChange({ dataset_id: v })}
          disabled={!credentialId || datasetsLoading}
        >
          <SelectTrigger className="h-7 text-xs">
            <SelectValue
              placeholder={
                !credentialId
                  ? "Select a credential first"
                  : datasetsLoading
                    ? "Loading..."
                    : "Select a knowledge base..."
              }
            />
          </SelectTrigger>
          <SelectContent>
            {datasets?.map((ds) => (
              <SelectItem key={ds.id} value={ds.id}>
                <div className="flex items-center gap-2">
                  <span>{ds.name}</span>
                  <span className="text-[10px] text-muted-foreground">
                    {ds.document_count} file{ds.document_count !== 1 ? "s" : ""}
                    {" · "}
                    {ds.chunk_count} chunk{ds.chunk_count !== 1 ? "s" : ""}
                  </span>
                </div>
              </SelectItem>
            ))}
            {datasets?.length === 0 && (
              <div className="px-2 py-1.5 text-xs text-muted-foreground">
                No knowledge bases found
              </div>
            )}
          </SelectContent>
        </Select>
      </div>

      <div className="space-y-1">
        <Label className="text-xs">Chat Assistant (multi-turn)</Label>
        <Select
          value={chatId}
          onValueChange={(v) =>
            onChange({ chat_id: v === "__none__" ? "" : v })
          }
          disabled={!credentialId || chatsLoading}
        >
          <SelectTrigger className="h-7 text-xs">
            <SelectValue placeholder="Optional — enables conversational RAG" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__none__">None (single retrieval)</SelectItem>
            {chats?.map((ch) => (
              <SelectItem key={ch.id} value={ch.id}>
                <span>{ch.name}</span>
              </SelectItem>
            ))}
            {chats?.length === 0 && (
              <div className="px-2 py-1.5 text-xs text-muted-foreground">
                No chat assistants found
              </div>
            )}
          </SelectContent>
        </Select>
      </div>

      <div className="space-y-1">
        <Label className="text-xs">Retrieval Mode</Label>
        <Select
          value={fetchMode}
          onValueChange={(v) => onChange({ fetch_mode: v })}
        >
          <SelectTrigger className="h-7 text-xs">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="search">Search (similarity)</SelectItem>
            <SelectItem value="fetch_all">Fetch All Records</SelectItem>
          </SelectContent>
        </Select>
        <p className="text-[10px] text-muted-foreground">
          {fetchMode === "fetch_all"
            ? "Returns all records from the knowledge base."
            : "Searches using user input as query."}
        </p>
      </div>

      <ConfigInput
        label="Top K"
        type="number"
        value={String(config.top_k ?? 5)}
        onChange={(v) => onChange({ top_k: parseInt(v) || 5 })}
      />
      <ConfigInput
        label="Similarity Threshold"
        type="number"
        value={String(config.similarity_threshold ?? 0.5)}
        onChange={(v) =>
          onChange({ similarity_threshold: parseFloat(v) || 0.5 })
        }
      />

      <div className="space-y-1">
        <Label className="text-xs">Reranking</Label>
        <Select
          value={rerankMode}
          onValueChange={(v) => {
            if (v === "local") onChange({ rerank_id: LOCAL_RERANKER_ID });
            else if (v === "none") onChange({ rerank_id: undefined });
          }}
        >
          <SelectTrigger className="h-7 text-xs">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="local">Local (BGE Reranker v2)</SelectItem>
            <SelectItem value="custom">Custom API Model</SelectItem>
            <SelectItem value="none">None</SelectItem>
          </SelectContent>
        </Select>
        {rerankMode === "custom" && (
          <ConfigInput
            label=""
            value={rerankId}
            onChange={(v) => onChange({ rerank_id: v || undefined })}
            placeholder="model@instance@provider"
          />
        )}
      </div>
    </div>
  );
}
