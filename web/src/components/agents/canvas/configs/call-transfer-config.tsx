"use client";

import { ConfigInput, ConfigSelect } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function CallTransferConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Transfer Mode"
        value={(config.mode as string) ?? "blind"}
        onChange={(v) => onChange({ mode: v })}
        options={[
          { value: "blind", label: "Blind Transfer" },
          { value: "attended", label: "Attended Transfer" },
          { value: "queue", label: "Queue Transfer" },
        ]}
      />
      <ConfigInput
        label="Target Number"
        value={(config.target as string) ?? ""}
        onChange={(v) => onChange({ target: v })}
        placeholder="+1234567890"
      />
      <ConfigInput
        label="Caller ID"
        value={(config.caller_id as string) ?? ""}
        onChange={(v) => onChange({ caller_id: v })}
        placeholder="Override caller ID (optional)"
      />
      <ConfigInput
        label="Ring Timeout (s)"
        type="number"
        value={(config.ring_timeout_s as number) ?? 30}
        onChange={(v) => onChange({ ring_timeout_s: parseInt(v) || 30 })}
      />
      {(config.mode as string) === "attended" && (
        <ConfigInput
          label="Announcement"
          value={(config.announcement as string) ?? ""}
          onChange={(v) => onChange({ announcement: v })}
          placeholder="Message to play before transfer"
        />
      )}
    </div>
  );
}
