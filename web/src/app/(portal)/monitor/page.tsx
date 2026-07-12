"use client";

import { useState } from "react";
import { useSearchParams } from "next/navigation";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import AnalyticsPage from "@/app/(portal)/analytics/page";
import BillingPage from "@/app/(portal)/settings/billing/page";
import { HealthTab, TenantsTab } from "@/components/admin/admin-tabs";

const TABS = [
  { value: "analytics", label: "Analytics" },
  { value: "health", label: "System Health" },
  { value: "tenants", label: "Tenants" },
  { value: "billing", label: "Billing" },
] as const;

type TabValue = (typeof TABS)[number]["value"];

export default function MonitorPage() {
  const searchParams = useSearchParams();
  const initialTab = (searchParams.get("tab") as TabValue) || "analytics";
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
          {tab === "analytics" && <AnalyticsPage />}
          {tab === "health" && <HealthTab />}
          {tab === "tenants" && <TenantsTab />}
          {tab === "billing" && <BillingPage />}
        </div>
      </Tabs>
    </div>
  );
}
