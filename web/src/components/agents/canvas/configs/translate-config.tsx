"use client";

import { useMemo } from "react";
import { ConfigSelect, ConfigInput, CredentialPicker } from "./shared";
import { useCredentials } from "@/hooks/use-agent-credentials";
import { useWellKnownProviders } from "@/hooks/use-provider-settings";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

const sourceLanguageOptions = [
  { value: "auto", label: "Auto-detect" },
  { value: "English", label: "English" },
  { value: "Hindi", label: "Hindi" },
  { value: "Spanish", label: "Spanish" },
  { value: "French", label: "French" },
  { value: "German", label: "German" },
  { value: "Portuguese", label: "Portuguese" },
  { value: "Chinese", label: "Chinese (Mandarin)" },
  { value: "Japanese", label: "Japanese" },
  { value: "Korean", label: "Korean" },
  { value: "Arabic", label: "Arabic" },
  { value: "Russian", label: "Russian" },
  { value: "Italian", label: "Italian" },
  { value: "Tamil", label: "Tamil" },
  { value: "Telugu", label: "Telugu" },
  { value: "Bengali", label: "Bengali" },
  { value: "Marathi", label: "Marathi" },
  { value: "Gujarati", label: "Gujarati" },
  { value: "Urdu", label: "Urdu" },
];

const targetLanguageOptions = sourceLanguageOptions.filter(
  (o) => o.value !== "auto"
);

export function TranslateConfig({ config, onChange }: Props) {
  const credentialId = (config.credential_id as string) ?? "";
  const model = (config.model as string) ?? "";

  const { data: credentials } = useCredentials();
  const { data: providers } = useWellKnownProviders("llm");

  const selectedProvider = useMemo(() => {
    if (!credentialId || !credentials || !providers) return null;
    const cred = credentials.find((c) => c.credential_id === credentialId);
    if (!cred) return null;
    return providers.find((p) => p.name === cred.provider) ?? null;
  }, [credentialId, credentials, providers]);

  const hasCredentials = credentials && credentials.filter((c) => c.credential_type === "llm_provider").length > 0;

  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Source Language"
        value={(config.source_language as string) ?? "auto"}
        onChange={(v) => onChange({ source_language: v })}
        options={sourceLanguageOptions}
      />
      <ConfigSelect
        label="Target Language"
        value={(config.target_language as string) ?? "Hindi"}
        onChange={(v) => onChange({ target_language: v })}
        options={targetLanguageOptions}
      />
      <ConfigInput
        label="Input Variable"
        value={(config.input_variable as string) ?? "user_input"}
        onChange={(v) => onChange({ input_variable: v })}
        placeholder="user_input"
      />
      <ConfigInput
        label="Output Variable"
        value={(config.output_variable as string) ?? "translated_text"}
        onChange={(v) => onChange({ output_variable: v })}
        placeholder="translated_text"
      />
      <CredentialPicker
        label="LLM Credential"
        value={credentialId}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="llm_provider"
      />
      {!hasCredentials && (
        <p className="text-[10px] text-muted-foreground">
          No LLM credentials configured. Platform default will be used.
        </p>
      )}
      <div className="space-y-1.5">
        <ConfigInput
          label="Model"
          value={model}
          onChange={(v) => onChange({ model: v })}
          placeholder={selectedProvider?.example_models?.[0] || "Platform default"}
        />
        {selectedProvider && selectedProvider.example_models.length > 0 && (
          <div className="flex flex-wrap gap-1">
            {selectedProvider.example_models.map((m) => (
              <button
                type="button"
                key={m}
                className={`text-[10px] px-1.5 py-0.5 rounded transition-colors cursor-pointer ${
                  model === m
                    ? "bg-primary text-primary-foreground"
                    : "bg-muted hover:bg-muted-foreground/20"
                }`}
                onClick={() => onChange({ model: m })}
              >
                {m}
              </button>
            ))}
          </div>
        )}
      </div>
      <p className="text-[10px] text-muted-foreground">
        Translates text from the input variable and stores the result in the
        output variable. Use {"{{translated_text}}"} in downstream nodes.
      </p>
    </div>
  );
}
