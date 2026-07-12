import { redirect } from "next/navigation";

export default function JobsPage() {
  redirect("/speech-studio?tab=batch");
}
