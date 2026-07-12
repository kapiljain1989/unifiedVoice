import { redirect } from "next/navigation";

export default function TranscriptsPage() {
  redirect("/speech-studio?tab=batch");
}
