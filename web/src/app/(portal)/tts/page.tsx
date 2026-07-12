import { redirect } from "next/navigation";

export default function TTSPage() {
  redirect("/speech-studio?tab=tts");
}
