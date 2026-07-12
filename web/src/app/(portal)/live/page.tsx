import { redirect } from "next/navigation";

export default function LivePage() {
  redirect("/speech-studio?tab=live");
}
