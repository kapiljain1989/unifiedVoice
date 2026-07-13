"use client";

import { useState } from "react";
import { useSearchParams, redirect } from "next/navigation";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { cn } from "@/lib/utils";
import { ConsoleTab } from "@/components/call-center/console-tab";
import { SupervisorTab } from "@/components/call-center/supervisor-tab";
import { CallsTab } from "@/components/call-center/calls-tab";

const gatewayEnabled = process.env.NEXT_PUBLIC_VOICE_GATEWAY_ENABLED !== "false";

export default function CallCenterPage() {
  if (!gatewayEnabled) redirect("/dashboard");
  const searchParams = useSearchParams();
  const initialTab = searchParams.get("tab") || "console";
  const [tab, setTab] = useState(initialTab);

  return (
    <div className="space-y-4">
      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="console">Console</TabsTrigger>
          <TabsTrigger value="supervisor">Supervisor</TabsTrigger>
          <TabsTrigger value="calls">Calls</TabsTrigger>
        </TabsList>
        <div className={cn("mt-4", tab !== "console" && "hidden")}>
          <ConsoleTab />
        </div>
        <div className={cn("mt-4", tab !== "supervisor" && "hidden")}>
          <SupervisorTab />
        </div>
        <div className={cn("mt-4", tab !== "calls" && "hidden")}>
          <CallsTab />
        </div>
      </Tabs>
    </div>
  );
}
