"use client";

import { StatCards } from "@/components/dashboard/stat-cards";
import { RecentJobsTable } from "@/components/dashboard/recent-jobs-table";

export default function DashboardPage() {
  return (
    <div className="space-y-6">
      <StatCards />
      <RecentJobsTable />
    </div>
  );
}
