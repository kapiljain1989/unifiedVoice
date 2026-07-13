"use client";

import { Textarea } from "@/components/ui/textarea";
import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import { ConfigSelect, ConfigInput, ConfigField, CredentialPicker } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function LLMBrainConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Provider"
        value={(config.provider as string) ?? "openai"}
        onChange={(v) => onChange({ provider: v })}
        options={[
          { value: "openai", label: "OpenAI" },
          { value: "anthropic", label: "Anthropic" },
          { value: "groq", label: "Groq" },
          { value: "mistral", label: "Mistral AI" },
          { value: "deepseek", label: "DeepSeek" },
          { value: "together-ai", label: "Together AI" },
          { value: "fireworks", label: "Fireworks AI" },
          { value: "openrouter", label: "OpenRouter" },
          { value: "perplexity", label: "Perplexity" },
          { value: "cohere", label: "Cohere" },
          { value: "ollama", label: "Ollama (Local)" },
          { value: "vllm", label: "vLLM (Local)" },
          { value: "lmstudio", label: "LM Studio (Local)" },
        ]}
      />
      <ConfigInput
        label="Model"
        value={(config.model as string) ?? "gpt-4o"}
        onChange={(v) => onChange({ model: v })}
        placeholder="gpt-4o"
      />
      <ConfigField label="System Prompt">
        <Textarea
          value={(config.system_prompt as string) ?? ""}
          onChange={(e) => onChange({ system_prompt: e.target.value })}
          rows={4}
          className="text-xs"
          placeholder="You are a helpful voice assistant..."
        />
      </ConfigField>
      <ConfigInput
        label="Temperature"
        type="number"
        value={String(config.temperature ?? 0.7)}
        onChange={(v) => onChange({ temperature: parseFloat(v) || 0.7 })}
      />
      <ConfigInput
        label="Max Tokens"
        type="number"
        value={String(config.max_tokens ?? 1024)}
        onChange={(v) => onChange({ max_tokens: parseInt(v) || 1024 })}
      />
      <div className="flex items-center justify-between">
        <Label className="text-xs">Tools Enabled</Label>
        <Switch
          checked={!!config.tools_enabled}
          onCheckedChange={(v) => onChange({ tools_enabled: v })}
        />
      </div>
      <div className="flex items-center justify-between">
        <Label className="text-xs">Speculative Prefetch</Label>
        <Switch
          checked={!!config.enable_prefetch}
          onCheckedChange={(v) => onChange({ enable_prefetch: v })}
        />
      </div>
      <CredentialPicker
        value={(config.credential_id as string) ?? ""}
        onChange={(v) => onChange({ credential_id: v })}
        typeFilter="llm_provider"
      />
      <div className="border-t pt-3 mt-3">
        <Label className="text-xs text-muted-foreground mb-2 block">MCP Prompt Template (optional)</Label>
        <div className="space-y-2">
          <ConfigInput
            label="MCP Server URI"
            value={(config.mcp_prompt_server as string) ?? ""}
            onChange={(v) => onChange({ mcp_prompt_server: v })}
            placeholder="stdio://./my-server"
          />
          <ConfigInput
            label="Prompt Name"
            value={(config.mcp_prompt_name as string) ?? ""}
            onChange={(v) => onChange({ mcp_prompt_name: v })}
            placeholder="system-prompt"
          />
        </div>
        <p className="text-[10px] text-muted-foreground mt-1">
          When set, fetches the system prompt from an MCP server at runtime.
        </p>
      </div>
    </div>
  );
}
