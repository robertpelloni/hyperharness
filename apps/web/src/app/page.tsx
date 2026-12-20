import { redirect } from "next/navigation";

// Root must not 404: first-time users land on the unified control plane.
// Organizing under /dashboard is intentional (One UI by Default); the root
// simply forwards so the mental model is "open the app, you're in".
export default function HomePage() {
  redirect("/dashboard");
}
