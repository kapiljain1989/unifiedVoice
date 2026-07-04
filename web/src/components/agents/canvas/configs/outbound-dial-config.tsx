"use client";

import { ConfigInput, ConfigField } from "./shared";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useTrunks } from "@/hooks/use-console";
import { Loader2 } from "lucide-react";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function OutboundDialConfig({ config, onChange }: Props) {
  const { data: trunks, isLoading, error } = useTrunks();

  return (
    <div className="space-y-3">
      <ConfigField label="SIP Trunk">
        {isLoading ? (
          <div className="flex items-center gap-2 text-xs text-muted-foreground py-1">
            <Loader2 className="h-3 w-3 animate-spin" />
            Loading trunks…
          </div>
        ) : error ? (
          <p className="text-xs text-red-600">Failed to load trunks</p>
        ) : !trunks || trunks.length === 0 ? (
          <p className="text-xs text-muted-foreground">
            No trunks found. Add one in Settings → Telephony.
          </p>
        ) : (
          <Select
            value={(config.trunk_id as string) || undefined}
            onValueChange={(v) => onChange({ trunk_id: v })}
          >
            <SelectTrigger className="h-7 text-xs">
              <SelectValue placeholder="Select trunk..." />
            </SelectTrigger>
            <SelectContent>
              {trunks.map((t) => (
                <SelectItem key={t.id} value={t.id}>
                  {t.name} ({t.provider})
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
      </ConfigField>

      <ConfigInput
        label="Caller ID"
        value={(config.caller_id as string) ?? ""}
        onChange={(v) => onChange({ caller_id: v })}
        placeholder="+1234567890"
      />

      <ConfigInput
        label="Phone Number"
        value={(config.phone_number as string) ?? ""}
        onChange={(v) => onChange({ phone_number: v })}
        placeholder="Static number or leave empty for variable"
      />

      <ConfigInput
        label="Phone Number Variable"
        value={(config.phone_number_variable as string) ?? ""}
        onChange={(v) => onChange({ phone_number_variable: v })}
        placeholder="e.g. phone, mobile"
      />

      <p className="text-[11px] text-muted-foreground">
        Set a static phone number above, or use a variable name to pull the
        number from a previous node (e.g. a KB record field).
      </p>

      <ConfigInput
        label="Voice Source Variable"
        value={(config.voice_source as string) ?? ""}
        onChange={(v) => onChange({ voice_source: v })}
        placeholder="e.g. tts_audio, llm_response"
      />

      <p className="text-[11px] text-muted-foreground">
        Variable containing the audio or text to play. Use <code>tts_audio</code> for
        pre-built WAV from TTS (wav mode), or <code>llm_response</code> for text
        that will be synthesized at dial time.
      </p>

      <ConfigInput
        label="Dial Timeout (s)"
        type="number"
        value={(config.dial_timeout_s as number) ?? 30}
        onChange={(v) => onChange({ dial_timeout_s: parseInt(v) || 30 })}
      />

      <ConfigInput
        label="Recording Directory"
        value={(config.record_dir as string) ?? ""}
        onChange={(v) => onChange({ record_dir: v })}
        placeholder="/var/lib/freeswitch/recordings"
      />

      <p className="text-[11px] text-muted-foreground">
        Optional. FreeSWITCH path where call recordings are saved.
        Leave empty to skip recording.
      </p>
    </div>
  );
}
