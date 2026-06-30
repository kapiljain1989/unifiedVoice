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

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function DatabaseNodeConfig({ config, onChange }: Props) {
  const mode = (config.mode as string) ?? "text_to_sql";

  return (
    <div className="space-y-3">
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="database"
      />
      <div className="space-y-1">
        <Label className="text-xs">Mode</Label>
        <Select
          value={mode}
          onValueChange={(v) => onChange({ mode: v })}
        >
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="text_to_sql">Text-to-SQL</SelectItem>
            <SelectItem value="saved_query">Saved Query</SelectItem>
          </SelectContent>
        </Select>
      </div>
      {mode === "saved_query" && (
        <ConfigInput
          label="Saved Query ID"
          value={(config.saved_query_id as string) ?? ""}
          onChange={(v) => onChange({ saved_query_id: v })}
          placeholder="query-id"
        />
      )}
    </div>
  );
}
