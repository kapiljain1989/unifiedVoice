"use client";

import { ConfigSelect, ConfigInput } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

export function VariableConfig({ config, onChange }: Props) {
  return (
    <div className="space-y-3">
      <ConfigSelect
        label="Action"
        value={(config.action as string) ?? "get"}
        onChange={(v) => onChange({ action: v })}
        options={[
          { value: "get", label: "Get Variable" },
          { value: "set", label: "Set Variable" },
        ]}
      />
      <ConfigInput
        label="Variable Name"
        value={(config.var_name as string) ?? ""}
        onChange={(v) => onChange({ var_name: v })}
        placeholder="my_variable"
      />
      {(config.action as string) === "set" && (
        <ConfigInput
          label="Default Value"
          value={(config.var_value as string) ?? ""}
          onChange={(v) => onChange({ var_value: v })}
          placeholder="default"
        />
      )}
    </div>
  );
}
