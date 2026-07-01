"use client";

import { ConfigInput, ConfigSelect, CredentialPicker } from "./shared";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function SIPGatewayConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="telephony"
      />
      <ConfigInput
        label="Phone Number"
        value={(config.phone_number as string) ?? ""}
        onChange={(v) => onChange({ phone_number: v })}
        placeholder="+1234567890"
      />
      <ConfigInput
        label="Welcome Message"
        value={(config.welcome_message as string) ?? ""}
        onChange={(v) => onChange({ welcome_message: v })}
        placeholder="Hello, how can I help you?"
      />
      <ConfigInput
        label="Max Call Duration (s)"
        type="number"
        value={(config.max_call_duration_s as number) ?? 3600}
        onChange={(v) => onChange({ max_call_duration_s: parseInt(v) || 3600 })}
      />
      <ConfigSelect
        label="Caller ID Mode"
        value={(config.caller_id_mode as string) ?? "pass_through"}
        onChange={(v) => onChange({ caller_id_mode: v })}
        options={[
          { value: "pass_through", label: "Pass Through" },
          { value: "mask", label: "Mask" },
        ]}
      />
      <div className="flex items-center justify-between">
        <Label className="text-xs">Record Calls</Label>
        <Switch
          checked={(config.record_calls as boolean) ?? false}
          onCheckedChange={(v) => onChange({ record_calls: v })}
        />
      </div>
    </div>
  );
}
