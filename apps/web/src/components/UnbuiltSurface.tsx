import Link from 'next/link';
import { Construction } from 'lucide-react';

type UnbuiltSurfaceProps = {
  title: string;
  purpose: string;
  plannedFor?: string;
};

/**
 * Honest placeholder for a nav target whose backing surface is not built yet.
 * Renders a clear "not built" state instead of a 404 or a silent empty chart.
 */
export function UnbuiltSurface({ title, purpose, plannedFor }: UnbuiltSurfaceProps) {
  return (
    <div className="container mx-auto p-6 max-w-3xl">
      <div className="flex items-start gap-4 rounded-xl border border-amber-500/30 bg-amber-950/10 p-8">
        <div className="h-12 w-12 shrink-0 rounded-lg border border-amber-500/30 bg-amber-900/20 flex items-center justify-center">
          <Construction className="h-6 w-6 text-amber-400" aria-hidden="true" />
        </div>
        <div className="space-y-3">
          <h1 className="text-2xl font-bold tracking-tight text-amber-200">{title}</h1>
          <p className="text-sm text-amber-100/80">{purpose}</p>
          <p className="text-sm text-muted-foreground">
            This surface is <strong className="text-amber-300">not built yet</strong>. The navigation
            target exists so the planned home is discoverable, but no backend or UI is wired here.
            Nothing on this page is live data.
          </p>
          {plannedFor ? (
            <p className="text-xs text-muted-foreground">Planned for: {plannedFor}</p>
          ) : null}
          <div className="flex gap-3 pt-2">
            <Link
              href="/dashboard"
              className="inline-flex items-center rounded-md border border-zinc-300 dark:border-zinc-700 px-3 py-1.5 text-sm text-zinc-200 hover:bg-zinc-800"
            >
              Back to dashboard
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}
