import { redirect } from "next/navigation";

export default function AdminPage() {
  redirect("/administration?tab=flags");
}
