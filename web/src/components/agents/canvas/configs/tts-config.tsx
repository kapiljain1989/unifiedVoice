"use client";

import { ConfigSelect, ConfigInput, CredentialPicker } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function TTSConfigPanel({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Provider"
        value={(config.provider as string) ?? "openai"}
        onChange={(v) => onChange({ provider: v })}
        options={[
          { value: "openai", label: "OpenAI" },
          { value: "elevenlabs", label: "ElevenLabs" },
          { value: "deepgram", label: "Deepgram Aura" },
          { value: "google", label: "Google Cloud TTS" },
          { value: "aws-polly", label: "AWS Polly" },
          { value: "huggingface", label: "HuggingFace" },
          { value: "piper", label: "Piper (Local)" },
          { value: "service", label: "Service (Delegate)" },
        ]}
      />
      <ConfigInput
        label="Voice"
        value={(config.voice as string) ?? "alloy"}
        onChange={(v) => onChange({ voice: v })}
        placeholder="alloy"
      />
      <ConfigInput
        label="Speed"
        type="number"
        value={String(config.speed ?? 1.0)}
        onChange={(v) => onChange({ speed: parseFloat(v) || 1.0 })}
      />
      <ConfigSelect
        label="Format"
        value={(config.format as string) ?? "pcm"}
        onChange={(v) => onChange({ format: v })}
        options={[
          { value: "pcm", label: "PCM" },
          { value: "mp3", label: "MP3" },
          { value: "opus", label: "Opus" },
        ]}
      />
      <ConfigSelect
        label="Output Mode"
        value={(config.output_mode as string) ?? "stream"}
        onChange={(v) => onChange({ output_mode: v })}
        options={[
          { value: "stream", label: "Stream (real-time)" },
          { value: "wav", label: "WAV (outbound calls)" },
        ]}
      />
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="tts_provider"
      />
    </div>
  );
}
