"use client";

import { StatCards } from "@/components/dashboard/stat-cards";
import { RecentJobsTable } from "@/components/dashboard/recent-jobs-table";

const batchEnabled = process.env.NEXT_PUBLIC_BATCH_ENABLED !== "false";

export default function DashboardPage() {
  return (
    <div className="space-y-6">
      <StatCards />
      {batchEnabled && <RecentJobsTable />}
    </div>
  );
}
