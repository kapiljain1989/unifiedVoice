"use client";

import { ConfigInput, CredentialPicker } from "./shared";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function ConferenceConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="telephony"
      />
      <ConfigInput
        label="Max Participants"
        type="number"
        value={(config.max_participants as number) ?? 10}
        onChange={(v) => onChange({ max_participants: parseInt(v) || 10 })}
      />
      <div className="flex items-center justify-between">
        <Label className="text-xs">Mute on Join</Label>
        <Switch
          checked={(config.mute_on_join as boolean) ?? false}
          onCheckedChange={(v) => onChange({ mute_on_join: v })}
        />
      </div>
      <div className="flex items-center justify-between">
        <Label className="text-xs">Record Conference</Label>
        <Switch
          checked={(config.record_conference as boolean) ?? false}
          onCheckedChange={(v) => onChange({ record_conference: v })}
        />
      </div>
    </div>
  );
}
