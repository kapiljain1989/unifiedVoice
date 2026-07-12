import { redirect } from "next/navigation";

export default function CallsPage() {
  redirect("/call-center?tab=calls");
}
