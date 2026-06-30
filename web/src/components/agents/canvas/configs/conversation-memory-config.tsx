"use client";

import { ConfigSelect, ConfigInput } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function ConversationMemoryConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Strategy"
        value={(config.strategy as string) ?? "sliding"}
        onChange={(v) => onChange({ strategy: v })}
        options={[
          { value: "sliding", label: "Sliding Window" },
          { value: "summary", label: "Summary" },
          { value: "full", label: "Full History" },
        ]}
      />
      <ConfigInput
        label="Max Tokens"
        type="number"
        value={String(config.max_tokens ?? 4096)}
        onChange={(v) => onChange({ max_tokens: parseInt(v) || 4096 })}
      />
    </div>
  );
}
