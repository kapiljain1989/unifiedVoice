"use client";

import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Input } from "@/components/ui/input";
import { useUploadStore } from "@/stores/upload-store";

const LANGUAGES = [
  { value: "en", label: "English" },
  { value: "es", label: "Spanish" },
  { value: "fr", label: "French" },
  { value: "de", label: "German" },
  { value: "pt", label: "Portuguese" },
  { value: "ja", label: "Japanese" },
  { value: "zh", label: "Chinese" },
  { value: "auto", label: "Auto-detect" },
];

export function UploadConfig() {
  const { config, setConfig } = useUploadStore();

  return (
    <div className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label>Language</Label>
          <Select
            value={config.language}
            onValueChange={(v) => v && setConfig({ language: v })}
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {LANGUAGES.map((lang) => (
                <SelectItem key={lang.value} value={lang.value}>
                  {lang.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <div className="space-y-2">
          <Label>Pipeline</Label>
          <Select
            value={config.pipeline}
            onValueChange={(v) => v && setConfig({ pipeline: v })}
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="quick">Quick (2 steps)</SelectItem>
              <SelectItem value="standard">Standard (5 steps)</SelectItem>
              <SelectItem value="full">Full (6 steps)</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div className="space-y-2">
          <Label>Priority</Label>
          <Select
            value={config.priority}
            onValueChange={(v) => v && setConfig({ priority: v })}
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="low">Low</SelectItem>
              <SelectItem value="normal">Normal</SelectItem>
              <SelectItem value="high">High</SelectItem>
              <SelectItem value="critical">Critical</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div className="space-y-2">
          <Label>Provider</Label>
          <Select
            value={config.provider}
            onValueChange={(v) => v && setConfig({ provider: v })}
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="auto">Auto</SelectItem>
              <SelectItem value="local">Local (Whisper)</SelectItem>
              <SelectItem value="openai">OpenAI</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      <div className="flex items-center gap-3">
        <Switch
          checked={config.diarization}
          onCheckedChange={(v) => setConfig({ diarization: v })}
        />
        <Label>Enable Speaker Diarization</Label>
      </div>

      {config.diarization && (
        <div className="space-y-2 max-w-xs">
          <Label>Expected Speakers</Label>
          <Input
            type="number"
            min={1}
            max={20}
            value={config.expectedSpeakers}
            onChange={(e) =>
              setConfig({ expectedSpeakers: parseInt(e.target.value) || 2 })
            }
          />
        </div>
      )}
    </div>
  );
}
