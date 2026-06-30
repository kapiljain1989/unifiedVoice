"use client";

import { Textarea } from "@/components/ui/textarea";
import { ConfigInput, ConfigField } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function FunctionConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigField label="Function Body">
        <Textarea
          value={(config.function_body as string) ?? ""}
          onChange={(e) => onChange({ function_body: e.target.value })}
          rows={8}
          className="text-xs font-mono"
          placeholder="// Write your function here..."
        />
      </ConfigField>
      <ConfigInput
        label="Timeout (ms)"
        type="number"
        value={String(config.timeout_ms ?? 5000)}
        onChange={(v) => onChange({ timeout_ms: parseInt(v) || 5000 })}
      />
    </div>
  );
}
