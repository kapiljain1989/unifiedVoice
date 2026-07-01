"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  Upload,
  ListTodo,
  FileText,
  Mic,
  BarChart3,
  Shield,
  Settings,
  ChevronLeft,
  ChevronRight,
  AudioLines,
  Volume2,
  Bot,
  Database,
  Headset,
  Eye,
  PhoneCall,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { useUiStore } from "@/stores/ui-store";

const navItems = [
  { label: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
  { label: "Upload", href: "/upload", icon: Upload },
  { label: "Jobs", href: "/jobs", icon: ListTodo },
  { label: "Transcripts", href: "/transcripts", icon: FileText },
  { label: "Live", href: "/live", icon: Mic },
  { label: "TTS", href: "/tts", icon: Volume2 },
  { label: "Agents", href: "/agents", icon: Bot },
  { label: "Console", href: "/console", icon: Headset },
  { label: "Supervisor", href: "/supervisor", icon: Eye },
  { label: "Calls", href: "/calls", icon: PhoneCall },
  { label: "Knowledge", href: "/knowledge", icon: Database },
  { label: "Analytics", href: "/analytics", icon: BarChart3 },
  { label: "Admin", href: "/admin", icon: Shield },
  { label: "Settings", href: "/settings", icon: Settings },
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
          const active =
            pathname === item.href || pathname.startsWith(item.href + "/");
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
