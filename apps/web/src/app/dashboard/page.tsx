import { DashboardHomeClient } from './DashboardHomeClient';

// Mission Control home: the parity-visible launch point (route.home in
// uiparity nav). The client component owns live trpc polling and the
// startup/overview render.
export default function DashboardHomePage() {
    return <DashboardHomeClient />;
}
