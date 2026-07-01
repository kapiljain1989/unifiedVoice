"use client";

import { ConfigInput, CredentialPicker } from "./shared";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function OutboundDialConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="telephony"
      />
      <ConfigInput
        label="Caller ID"
        value={(config.caller_id as string) ?? ""}
        onChange={(v) => onChange({ caller_id: v })}
        placeholder="+1234567890"
      />
      <ConfigInput
        label="Dial Timeout (s)"
        type="number"
        value={(config.dial_timeout_s as number) ?? 30}
        onChange={(v) => onChange({ dial_timeout_s: parseInt(v) || 30 })}
      />
      <ConfigInput
        label="Retries"
        type="number"
        value={(config.retries as number) ?? 0}
        onChange={(v) => onChange({ retries: parseInt(v) || 0 })}
      />
      <div className="flex items-center justify-between">
        <Label className="text-xs">Machine Detection</Label>
        <Switch
          checked={(config.machine_detection as boolean) ?? false}
          onCheckedChange={(v) => onChange({ machine_detection: v })}
        />
      </div>
    </div>
  );
}
