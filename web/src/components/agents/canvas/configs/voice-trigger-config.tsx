"use client";

import { ConfigSelect } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function VoiceTriggerConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Protocol"
        value={(config.protocol as string) ?? "websocket"}
        onChange={(v) => onChange({ protocol: v })}
        options={[
          { value: "websocket", label: "WebSocket" },
          { value: "sip", label: "SIP" },
          { value: "webrtc", label: "WebRTC" },
        ]}
      />
      <ConfigSelect
        label="Auth"
        value={(config.auth as string) ?? "jwt"}
        onChange={(v) => onChange({ auth: v })}
        options={[
          { value: "jwt", label: "JWT Token" },
          { value: "api_key", label: "API Key" },
          { value: "none", label: "None" },
        ]}
      />
    </div>
  );
}
