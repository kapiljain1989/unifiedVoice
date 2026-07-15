"use client";

import { useEffect } from "react";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useCredentials } from "@/hooks/use-agent-credentials";

interface ConfigFieldProps {
  label: string;
  children: React.ReactNode;
}

export function ConfigField({ label, children }: ConfigFieldProps) {
  return (
    <div className="space-y-1.5">
      <Label className="text-xs">{label}</Label>
      {children}
    </div>
  );
}

interface ConfigInputProps {
  label: string;
  value: string | number;
  onChange: (value: string) => void;
  type?: string;
  placeholder?: string;
}

export function ConfigInput({
  label,
  value,
  onChange,
  type = "text",
  placeholder,
}: ConfigInputProps) {
  return (
    <ConfigField label={label}>
      <Input
        type={type}
        value={value ?? ""}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className="h-7 text-xs"
      />
    </ConfigField>
  );
}

interface ConfigSelectProps {
  label: string;
  value: string;
  onChange: (value: string) => void;
  options: { value: string; label: string }[];
  placeholder?: string;
}

export function ConfigSelect({
  label,
  value,
  onChange,
  options,
  placeholder,
}: ConfigSelectProps) {
  return (
    <ConfigField label={label}>
      <Select value={value || undefined} onValueChange={(v) => onChange(v ?? "")}>
        <SelectTrigger className="h-7 text-xs">
          <SelectValue placeholder={placeholder ?? "Select..."} />
        </SelectTrigger>
        <SelectContent>
          {options.map((opt) => (
            <SelectItem key={opt.value} value={opt.value}>
              {opt.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </ConfigField>
  );
}

interface CredentialPickerProps {
  label?: string;
  value: string;
  onChange: (value: string) => void;
  typeFilter?: string;
}

export function CredentialPicker({
  label = "Credential",
  value,
  onChange,
  typeFilter,
}: CredentialPickerProps) {
  const { data: credentials } = useCredentials();
  const filtered = typeFilter
    ? credentials?.filter((c) => c.credential_type === typeFilter)
    : credentials;

  useEffect(() => {
    if (!value && filtered && filtered.length >= 1) {
      onChange(filtered[0].credential_id);
    }
  }, [value, filtered, onChange]);

  if (!filtered || filtered.length === 0) {
    return (
      <ConfigField label={label}>
        <p className="text-xs text-muted-foreground py-1">Platform Default</p>
      </ConfigField>
    );
  }

  if (filtered.length <= 1) {
    return null;
  }

  return (
    <ConfigSelect
      label={label}
      value={value}
      onChange={onChange}
      options={
        filtered.map((c) => ({
          value: c.credential_id,
          label: `${c.name} (${c.provider})`,
        }))
      }
      placeholder="Select credential..."
    />
  );
}
