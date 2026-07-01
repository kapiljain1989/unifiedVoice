"use client";

import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function TextConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <div className="space-y-1.5">
        <Label className="text-xs">Message</Label>
        <Textarea
          value={(config.message as string) ?? ""}
          onChange={(e) => onChange({ message: e.target.value })}
          placeholder="Enter the text message to send..."
          className="text-xs min-h-[80px] resize-y"
        />
      </div>
      <p className="text-[10px] text-muted-foreground">
        Sends a static text message to the user. Supports variable interpolation with {"{{var_name}}"}.
      </p>
    </div>
  );
}
