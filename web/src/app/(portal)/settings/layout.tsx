"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";

const gatewayEnabled = process.env.NEXT_PUBLIC_VOICE_GATEWAY_ENABLED !== "false";

const tabs = [
  { label: "Profile", href: "/settings/profile" },
  { label: "Members", href: "/settings/members" },
  { label: "Webhooks", href: "/settings/webhooks" },
  ...(gatewayEnabled ? [{ label: "Telephony", href: "/settings/telephony" }] : []),
  { label: "Billing", href: "/settings/billing" },
  { label: "API Keys", href: "/settings/api-keys" },
  { label: "Providers", href: "/settings/providers" },
  { label: "Advanced", href: "/settings/advanced" },
];

export default function SettingsLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const pathname = usePathname();

  return (
    <div className="space-y-6">
      <nav className="flex gap-4 border-b">
        {tabs.map((tab) => (
          <Link
            key={tab.href}
            href={tab.href}
            className={cn(
              "pb-2 text-sm font-medium transition-colors border-b-2 -mb-px",
              pathname === tab.href
                ? "border-primary text-foreground"
                : "border-transparent text-muted-foreground hover:text-foreground"
            )}
          >
            {tab.label}
          </Link>
        ))}
      </nav>
      {children}
    </div>
  );
}
