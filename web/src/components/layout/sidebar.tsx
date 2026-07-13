"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  ChevronLeft,
  ChevronRight,
  AudioLines,
  Bot,
  Database,
  Headset,
  Activity,
  SlidersHorizontal,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { useUiStore } from "@/stores/ui-store";

const gatewayEnabled = process.env.NEXT_PUBLIC_VOICE_GATEWAY_ENABLED !== "false";

const navItems = [
  { label: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
  { label: "Speech Studio", href: "/speech-studio", icon: AudioLines },
  { label: "Agents", href: "/agents", icon: Bot },
  ...(gatewayEnabled ? [{ label: "Call Center", href: "/call-center", icon: Headset }] : []),
  { label: "Knowledge", href: "/knowledge", icon: Database },
  { label: "Monitor", href: "/monitor", icon: Activity },
  { label: "Administration", href: "/administration", icon: SlidersHorizontal },
];

export function Sidebar() {
  const pathname = usePathname();
  const { sidebarCollapsed, toggleSidebar } = useUiStore();

  return (
    <aside
      className={cn(
        "hidden md:flex flex-col border-r bg-sidebar text-sidebar-foreground transition-all duration-200",
        sidebarCollapsed ? "w-16" : "w-56"
      )}
    >
      <div className="flex h-14 items-center border-b px-3">
        <Link href="/dashboard" className="flex items-center gap-2 font-semibold">
          <AudioLines className="h-6 w-6 shrink-0 text-primary" />
          {!sidebarCollapsed && <span>UnifiedVoice</span>}
        </Link>
      </div>

      <nav className="flex-1 space-y-1 p-2">
        {navItems.map((item) => {
          const speechStudioPaths = ["/speech-studio", "/jobs", "/transcripts", "/upload", "/live", "/tts"];
          const callCenterPaths = ["/call-center", "/console", "/supervisor", "/calls"];
          const adminPaths = ["/administration", "/settings", "/admin"];
          const monitorPaths = ["/monitor", "/analytics"];
          const active =
            pathname === item.href ||
            pathname.startsWith(item.href + "/") ||
            (item.href === "/speech-studio" && speechStudioPaths.some((p) => pathname.startsWith(p))) ||
            (item.href === "/call-center" && callCenterPaths.some((p) => pathname.startsWith(p))) ||
            (item.href === "/administration" && adminPaths.some((p) => pathname === p || pathname.startsWith(p + "/"))) ||
            (item.href === "/monitor" && monitorPaths.some((p) => pathname === p || pathname.startsWith(p + "/")));
          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors",
                active
                  ? "bg-sidebar-accent text-sidebar-accent-foreground"
                  : "text-sidebar-foreground/70 hover:bg-sidebar-accent/50 hover:text-sidebar-accent-foreground"
              )}
            >
              <item.icon className="h-4 w-4 shrink-0" />
              {!sidebarCollapsed && <span>{item.label}</span>}
            </Link>
          );
        })}
      </nav>

      <div className="border-t p-2">
        <Button
          variant="ghost"
          size="sm"
          className="w-full justify-center"
          onClick={toggleSidebar}
        >
          {sidebarCollapsed ? (
            <ChevronRight className="h-4 w-4" />
          ) : (
            <ChevronLeft className="h-4 w-4" />
          )}
        </Button>
      </div>
    </aside>
  );
}
