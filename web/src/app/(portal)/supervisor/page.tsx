import { redirect } from "next/navigation";

export default function SupervisorPage() {
  redirect("/call-center?tab=supervisor");
}
