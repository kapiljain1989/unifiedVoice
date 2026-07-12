"use client";

import { Menu, LayoutDashboard, AudioLines, Bot, Headset, Database, Activity, SlidersHorizontal } from "lucide-react";
import { usePathname } from "next/navigation";
import { Button } from "@/components/ui/button";
import { ThemeToggle } from "@/components/theme-toggle";
import { UserMenu } from "./user-menu";
import { NotificationBell } from "./notification-bell";
import { MobileSidebar } from "./mobile-sidebar";
import { useState } from "react";

const PAGE_TITLES: { match: string; label: string; icon: typeof LayoutDashboard }[] = [
  { match: "/dashboard", label: "Dashboard", icon: LayoutDashboard },
  { match: "/speech-studio", label: "Speech Studio", icon: AudioLines },
  { match: "/agents", label: "Agents", icon: Bot },
  { match: "/call-center", label: "Call Center", icon: Headset },
  { match: "/console", label: "Call Center", icon: Headset },
  { match: "/supervisor", label: "Call Center", icon: Headset },
  { match: "/calls", label: "Call Center", icon: Headset },
  { match: "/knowledge", label: "Knowledge", icon: Database },
  { match: "/monitor", label: "Monitor", icon: Activity },
  { match: "/analytics", label: "Monitor", icon: Activity },
  { match: "/administration", label: "Administration", icon: SlidersHorizontal },
  { match: "/settings", label: "Administration", icon: SlidersHorizontal },
  { match: "/admin", label: "Administration", icon: SlidersHorizontal },
];

export function Topbar() {
  const [mobileOpen, setMobileOpen] = useState(false);
  const pathname = usePathname();
  const page = PAGE_TITLES.find((p) => pathname === p.match || pathname.startsWith(p.match + "/"));

  return (
    <header className="sticky top-0 z-40 flex h-14 items-center gap-4 border-b bg-background px-4">
      <Button
        variant="ghost"
        size="icon"
        className="md:hidden"
        onClick={() => setMobileOpen(true)}
      >
        <Menu className="h-5 w-5" />
      </Button>

      {page && (
        <div className="flex items-center gap-2">
          <page.icon className="h-4 w-4 text-primary" />
          <span className="text-sm font-semibold">{page.label}</span>
        </div>
      )}

      <div className="flex-1" />

      <ThemeToggle />
      <NotificationBell />
      <UserMenu />

      <MobileSidebar open={mobileOpen} onClose={() => setMobileOpen(false)} />
    </header>
  );
}
