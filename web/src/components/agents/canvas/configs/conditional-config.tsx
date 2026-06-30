"use client";

import { ConfigInput, ConfigField } from "./shared";

interface Props {
  config: Record<string, unknown>;
  onChange: (config: Record<string, unknown>) => void;
}

interface ConditionBranch {
  id: string;
  expression: string;
  target_handle: string;
}

export function ConditionalConfig({ config, onChange }: Props) {
  const conditions = (config.conditions as ConditionBranch[]) ?? [];

  const updateCondition = (index: number, field: string, value: string) => {
    const updated = [...conditions];
    updated[index] = { ...updated[index], [field]: value };
    onChange({ conditions: updated });
  };

  const addCondition = () => {
    onChange({
      conditions: [
        ...conditions,
        { id: `branch_${conditions.length + 1}`, expression: "", target_handle: "" },
      ],
    });
  };

  const removeCondition = (index: number) => {
    onChange({ conditions: conditions.filter((_, i) => i !== index) });
  };

  return (
    <div className="space-y-3">
      <ConfigField label="Branches">
        <div className="space-y-2">
          {conditions.map((c, i) => (
            <div key={c.id} className="rounded border p-2 space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-[10px] font-medium text-muted-foreground">
                  Branch {i + 1}
                </span>
                <button
                  onClick={() => removeCondition(i)}
                  className="text-[10px] text-destructive hover:underline"
                >
                  Remove
                </button>
              </div>
              <ConfigInput
                label="Expression"
                value={c.expression}
                onChange={(v) => updateCondition(i, "expression", v)}
                placeholder="{{variable}} == 'value'"
              />
            </div>
          ))}
          <button
            onClick={addCondition}
            className="text-xs text-primary hover:underline"
          >
            + Add Branch
          </button>
        </div>
      </ConfigField>
    </div>
  );
}
