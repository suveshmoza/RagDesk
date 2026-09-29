import { DashboardView } from '@/components/dashboard/dashboard-view';
import { RequireAuth } from '@/components/RequireAuth';

export default function DashboardPage() {
  return (
    <RequireAuth>
      <DashboardView />
    </RequireAuth>
  );
}
