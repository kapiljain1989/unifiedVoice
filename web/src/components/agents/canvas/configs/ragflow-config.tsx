"use client";

import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import { ConfigInput, CredentialPicker } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function RAGFlowConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="ragflow"
      />
      <ConfigInput
        label="Dataset ID"
        value={(config.dataset_id as string) ?? ""}
        onChange={(v) => onChange({ dataset_id: v })}
        placeholder="dataset-id"
      />
      <ConfigInput
        label="Chat ID (multi-turn)"
        value={(config.chat_id as string) ?? ""}
        onChange={(v) => onChange({ chat_id: v })}
        placeholder="Optional — enables conversational RAG"
      />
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
        onChange={(v) => onChange({ similarity_threshold: parseFloat(v) || 0.5 })}
      />
      <div className="flex items-center justify-between">
        <Label className="text-xs">Reranking</Label>
        <Switch
          checked={!!config.reranking}
          onCheckedChange={(v) => onChange({ reranking: v })}
        />
      </div>
    </div>
  );
}
