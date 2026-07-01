"use client";

import { ConfigInput, ConfigSelect } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function WaitConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigInput
        label="Duration"
        type="number"
        value={(config.duration as number) ?? 1}
        onChange={(v) => onChange({ duration: parseFloat(v) || 1 })}
        placeholder="1"
      />
      <ConfigSelect
        label="Unit"
        value={(config.unit as string) ?? "seconds"}
        onChange={(v) => onChange({ unit: v })}
        options={[
          { value: "milliseconds", label: "Milliseconds" },
          { value: "seconds", label: "Seconds" },
          { value: "minutes", label: "Minutes" },
        ]}
      />
    </div>
  );
}
