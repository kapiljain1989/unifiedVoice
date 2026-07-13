import { redirect } from "next/navigation";

const batchEnabled = process.env.NEXT_PUBLIC_BATCH_ENABLED !== "false";

export default function JobsPage() {
  redirect(batchEnabled ? "/speech-studio?tab=batch" : "/speech-studio");
}
