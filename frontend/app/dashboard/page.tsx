import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';

export default function DashboardPage() {
  return (
    <section className='space-y-6'>
      <div className='space-y-1'>
        <h1 className='font-heading text-2xl font-semibold tracking-tight'>Dashboard</h1>
        <p className='max-w-2xl text-sm text-muted-foreground'>
          Feedback trends and offline eval summaries for this organization.
        </p>
      </div>
      <Card>
        <CardHeader>
          <CardTitle>Insights</CardTitle>
          <CardDescription>
            Live feedback trends and offline eval summaries will appear here. System telemetry stays
            in Grafana via the observability profile.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Empty className='border'>
            <EmptyHeader>
              <EmptyTitle>No metrics yet</EmptyTitle>
              <EmptyDescription>
                Aggregates land after the feedback dashboard API is connected.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        </CardContent>
      </Card>
    </section>
  );
}
