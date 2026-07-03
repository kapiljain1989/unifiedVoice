"use client";

import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function OutputVoiceConfig({ config, onChange }: Props) {
  const sourceVariable = (config.source_variable as string) ?? "";

  return (
    <div className="space-y-3">
      <div className="space-y-1">
        <Label className="text-xs">Source Variable</Label>
        <Input
          value={sourceVariable}
          onChange={(e) => onChange({ source_variable: e.target.value })}
          placeholder="rendered_message"
          className="h-7 text-xs font-mono"
        />
        <p className="text-[10px] text-muted-foreground">
          Session variable to convert to speech via TTS.
        </p>
      </div>
    </div>
  );
}
