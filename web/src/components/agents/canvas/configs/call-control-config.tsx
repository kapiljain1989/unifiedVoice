"use client";

import { ConfigInput, ConfigSelect } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function CallControlConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Action"
        value={(config.action as string) ?? "hold"}
        onChange={(v) => onChange({ action: v })}
        options={[
          { value: "hold", label: "Hold" },
          { value: "resume", label: "Resume" },
          { value: "mute", label: "Mute" },
          { value: "unmute", label: "Unmute" },
          { value: "hangup", label: "Hang Up" },
        ]}
      />
      {(config.action as string) === "hold" && (
        <ConfigInput
          label="Hold Music URL"
          value={(config.hold_music_url as string) ?? ""}
          onChange={(v) => onChange({ hold_music_url: v })}
          placeholder="https://example.com/music.mp3"
        />
      )}
    </div>
  );
}
