"use client";

import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import { ConfigSelect, ConfigInput, CredentialPicker } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function STTConfigPanel({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Provider"
        value={(config.provider as string) ?? "openai"}
        onChange={(v) => onChange({ provider: v })}
        options={[
          { value: "openai", label: "OpenAI Whisper" },
          { value: "local", label: "Local Whisper" },
          { value: "deepgram", label: "Deepgram" },
          { value: "google", label: "Google Speech" },
          { value: "azure", label: "Azure Cognitive" },
          { value: "aws", label: "AWS Transcribe" },
          { value: "assemblyai", label: "AssemblyAI" },
          { value: "sarvam", label: "Sarvam AI" },
          { value: "speechmatics", label: "Speechmatics" },
          { value: "service", label: "Service (Delegate)" },
        ]}
      />
      <ConfigInput
        label="Model"
        value={(config.model as string) ?? "whisper-1"}
        onChange={(v) => onChange({ model: v })}
        placeholder="whisper-1"
      />
      <ConfigSelect
        label="Language"
        value={(config.language as string) ?? "en"}
        onChange={(v) => onChange({ language: v })}
        options={[
          { value: "en", label: "English" },
          { value: "hi", label: "Hindi" },
          { value: "es", label: "Spanish" },
          { value: "fr", label: "French" },
          { value: "de", label: "German" },
          { value: "ja", label: "Japanese" },
          { value: "zh", label: "Chinese" },
          { value: "ko", label: "Korean" },
          { value: "pt", label: "Portuguese" },
          { value: "ar", label: "Arabic" },
          { value: "ru", label: "Russian" },
        ]}
      />
      <ConfigInput
        label="VAD Sensitivity"
        type="number"
        value={String(config.vad_sensitivity ?? 0.5)}
        onChange={(v) => onChange({ vad_sensitivity: parseFloat(v) || 0.5 })}
      />
      <div className="flex items-center justify-between">
        <Label className="text-xs">LLM-Assisted Correction</Label>
        <Switch
          checked={!!config.enable_correction}
          onCheckedChange={(v) => onChange({ enable_correction: v })}
        />
      </div>
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="stt_provider"
      />
    </div>
  );
}
