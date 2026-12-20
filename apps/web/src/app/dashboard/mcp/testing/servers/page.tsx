import { UnbuiltSurface } from '@/components/UnbuiltSurface';

export default function Page() {
    return (
        <UnbuiltSurface
            title="MCP Testing Lab — Server Target"
            purpose="Per-server testing playground. Target selection is parsed from the query string; the harness itself is not built yet."
        />
    );
}
