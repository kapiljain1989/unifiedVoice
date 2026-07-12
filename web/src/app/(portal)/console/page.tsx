import { redirect } from "next/navigation";

export default function ConsolePage() {
  redirect("/call-center?tab=console");
}
