"use client";

import { ConfigInput, ConfigSelect } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function DTMFConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigInput
        label="Max Digits"
        type="number"
        value={(config.max_digits as number) ?? 1}
        onChange={(v) => onChange({ max_digits: parseInt(v) || 1 })}
      />
      <ConfigInput
        label="Timeout (s)"
        type="number"
        value={(config.timeout_s as number) ?? 10}
        onChange={(v) => onChange({ timeout_s: parseInt(v) || 10 })}
      />
      <ConfigSelect
        label="Finish on Key"
        value={(config.finish_on_key as string) ?? "#"}
        onChange={(v) => onChange({ finish_on_key: v })}
        options={[
          { value: "#", label: "# (Hash)" },
          { value: "*", label: "* (Star)" },
          { value: "", label: "None" },
        ]}
      />
      <ConfigInput
        label="Prompt"
        value={(config.prompt as string) ?? ""}
        onChange={(v) => onChange({ prompt: v })}
        placeholder="Please enter your selection..."
      />
      <ConfigInput
        label="Variable Name"
        value={(config.variable_name as string) ?? "dtmf_input"}
        onChange={(v) => onChange({ variable_name: v })}
        placeholder="dtmf_input"
      />
    </div>
  );
}
