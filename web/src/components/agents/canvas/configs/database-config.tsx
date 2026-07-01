"use client";

import { useMemo } from "react";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { CredentialPicker } from "./shared";
import { useSavedQueries } from "@/hooks/use-database";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function DatabaseNodeConfig({ config, onChange }: Props) {
  const mode = (config.mode as string) ?? "text_to_sql";
  const credentialId = (config.credential_id as string) ?? "";
  const savedQueryId = (config.saved_query_id as string) ?? "";
  const params = (config.params as Record<string, string>) ?? {};
  const { data: savedQueries, isLoading } = useSavedQueries(credentialId);

  const selectedQuery = useMemo(
    () => savedQueries?.find((q) => q.id === savedQueryId),
    [savedQueries, savedQueryId]
  );

  const handleParamChange = (name: string, value: string) => {
    onChange({ params: { ...params, [name]: value } });
  };

  return (
    <div className="space-y-3">
      <CredentialPicker
        value={credentialId}
        onChange={(v) => onChange({ credential_id: v, saved_query_id: "", params: {} })}
        typeFilter="database"
      />
      <div className="space-y-1">
        <Label className="text-xs">Mode</Label>
        <Select
          value={mode}
          onValueChange={(v) => onChange({ mode: v })}
        >
          <SelectTrigger className="h-7 text-xs">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="text_to_sql">Text-to-SQL</SelectItem>
            <SelectItem value="saved_query">Saved Query</SelectItem>
          </SelectContent>
        </Select>
      </div>
      {mode === "saved_query" && (
        <>
          <div className="space-y-1">
            <Label className="text-xs">Saved Query</Label>
            <Select
              value={savedQueryId}
              onValueChange={(v) => onChange({ saved_query_id: v, params: {} })}
              disabled={!credentialId || isLoading}
            >
              <SelectTrigger className="h-7 text-xs">
                <SelectValue placeholder={
                  !credentialId
                    ? "Select a credential first"
                    : isLoading
                      ? "Loading..."
                      : "Select a saved query..."
                } />
              </SelectTrigger>
              <SelectContent>
                {savedQueries?.map((q) => (
                  <SelectItem key={q.id} value={q.id}>
                    <div className="flex flex-col">
                      <span>{q.name}</span>
                      {q.description && (
                        <span className="text-[10px] text-muted-foreground">{q.description}</span>
                      )}
                    </div>
                  </SelectItem>
                ))}
                {savedQueries?.length === 0 && (
                  <div className="px-2 py-1.5 text-xs text-muted-foreground">
                    No saved queries for this credential
                  </div>
                )}
              </SelectContent>
            </Select>
          </div>

          {selectedQuery && (
            <div className="space-y-2 rounded-md border p-2 bg-muted/30">
              <p className="text-[10px] text-muted-foreground font-mono break-all">
                {selectedQuery.sql_template}
              </p>

              {selectedQuery.parameters.length > 0 && (
                <div className="space-y-2 pt-1 border-t">
                  <Label className="text-[10px] font-semibold text-muted-foreground uppercase tracking-wider">
                    Parameters
                  </Label>
                  {selectedQuery.parameters.map((p) => (
                    <div key={p.name} className="space-y-0.5">
                      <Label className="text-xs">{p.name}</Label>
                      <Input
                        value={params[p.name] ?? p.default_value ?? ""}
                        onChange={(e) => handleParamChange(p.name, e.target.value)}
                        placeholder={p.default_value || `Enter ${p.name}...`}
                        className="h-7 text-xs"
                      />
                      <p className="text-[10px] text-muted-foreground">Type: {p.type || "string"}</p>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}
        </>
      )}
    </div>
  );
}
