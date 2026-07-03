"use client";

import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function OutputEndConfig({ config, onChange }: Props) {
  const message = (config.message as string) ?? "";

  return (
    <div className="space-y-3">
      <div className="space-y-1">
        <Label className="text-xs">End Message</Label>
        <Input
          value={message}
          onChange={(e) => onChange({ message: e.target.value })}
          placeholder="Session complete"
          className="h-7 text-xs"
        />
        <p className="text-[10px] text-muted-foreground">
          Optional message returned when the session ends.
        </p>
      </div>
    </div>
  );
}
