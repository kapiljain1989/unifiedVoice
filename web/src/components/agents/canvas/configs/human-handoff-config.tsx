"use client";

import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import { ConfigSelect, ConfigInput } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function HumanHandoffConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Transfer Protocol"
        value={(config.transfer_protocol as string) ?? "sip"}
        onChange={(v) => onChange({ transfer_protocol: v })}
        options={[
          { value: "sip", label: "SIP Transfer" },
          { value: "api", label: "API Callback" },
        ]}
      />
      <ConfigInput
        label="Agent Queue"
        value={(config.agent_queue as string) ?? ""}
        onChange={(v) => onChange({ agent_queue: v })}
        placeholder="support-queue"
      />
      <div className="flex items-center justify-between">
        <Label className="text-xs">Pass Conversation Context</Label>
        <Switch
          checked={config.context_passthrough !== false}
          onCheckedChange={(v) => onChange({ context_passthrough: v })}
        />
      </div>
    </div>
  );
}
