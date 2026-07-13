import { redirect } from "next/navigation";

const gatewayEnabled = process.env.NEXT_PUBLIC_VOICE_GATEWAY_ENABLED !== "false";

export default function CallsPage() {
  redirect(gatewayEnabled ? "/call-center?tab=calls" : "/dashboard");
}
