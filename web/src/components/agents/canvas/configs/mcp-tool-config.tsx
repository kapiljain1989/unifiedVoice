"use client";

import { ConfigSelect, ConfigInput, CredentialPicker } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function MCPToolConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="mcp_server"
      />
      <ConfigInput
        label="Selected Tools (comma-separated)"
        value={
          Array.isArray(config.selected_tools)
            ? (config.selected_tools as string[]).join(", ")
            : ""
        }
        onChange={(v) =>
          onChange({
            selected_tools: v
              .split(",")
              .map((s) => s.trim())
              .filter(Boolean),
          })
        }
        placeholder="tool1, tool2"
      />
      <ConfigInput
        label="Timeout (s)"
        type="number"
        value={String(config.timeout_s ?? 5)}
        onChange={(v) => onChange({ timeout_s: parseInt(v) || 5 })}
      />
      <ConfigInput
        label="Max Result Bytes"
        type="number"
        value={String(config.max_result_bytes ?? 10240)}
        onChange={(v) => onChange({ max_result_bytes: parseInt(v) || 10240 })}
      />
    </div>
  );
}
