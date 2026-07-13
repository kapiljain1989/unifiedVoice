"use client";

import { useState } from "react";
import { useSearchParams } from "next/navigation";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import ProfilePage from "@/app/(portal)/settings/profile/page";
import MembersPage from "@/app/(portal)/settings/members/page";
import TelephonySettingsPage from "@/app/(portal)/settings/telephony/page";
import WebhooksPage from "@/app/(portal)/settings/webhooks/page";
import ApiKeysPage from "@/app/(portal)/settings/api-keys/page";
import AdvancedSettingsPage from "@/app/(portal)/settings/advanced/page";
import ProviderSettingsPage from "@/app/(portal)/settings/providers/page";
import { FlagsTab, ConfigTab } from "@/components/admin/admin-tabs";

const TABS = [
  { value: "profile", label: "Profile" },
  { value: "members", label: "Members" },
  { value: "telephony", label: "Telephony" },
  { value: "webhooks", label: "Webhooks" },
  { value: "api-keys", label: "API Keys" },
  { value: "providers", label: "Providers" },
  { value: "pipeline", label: "Pipeline" },
  { value: "flags", label: "Feature Flags" },
  { value: "config", label: "System Config" },
] as const;

type TabValue = (typeof TABS)[number]["value"];

export default function AdministrationPage() {
  const searchParams = useSearchParams();
  const initialTab = (searchParams.get("tab") as TabValue) || "profile";
  const [tab, setTab] = useState<TabValue>(initialTab);

  return (
    <div className="space-y-4">
      <Tabs value={tab} onValueChange={(v) => setTab(v as TabValue)}>
        <TabsList>
          {TABS.map((t) => (
            <TabsTrigger key={t.value} value={t.value}>
              {t.label}
            </TabsTrigger>
          ))}
        </TabsList>
        <div className="mt-4">
          {tab === "profile" && <ProfilePage />}
          {tab === "members" && <MembersPage />}
          {tab === "telephony" && <TelephonySettingsPage />}
          {tab === "webhooks" && <WebhooksPage />}
          {tab === "api-keys" && <ApiKeysPage />}
          {tab === "providers" && <ProviderSettingsPage />}
          {tab === "pipeline" && <AdvancedSettingsPage />}
          {tab === "flags" && <FlagsTab />}
          {tab === "config" && <ConfigTab />}
        </div>
      </Tabs>
    </div>
  );
}
