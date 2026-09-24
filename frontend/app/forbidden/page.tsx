import Link from 'next/link';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export default function ForbiddenPage() {
  return (
    <Card className='max-w-lg'>
      <CardHeader>
        <CardTitle>
          <h1 className='text-base font-medium'>Forbidden</h1>
        </CardTitle>
        <CardDescription>
          You do not have permission to view this page. Ask an organization admin if you need
          access.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <Button
          variant='outline'
          nativeButton={false}
          render={<Link href='/' />}
        >
          Back to chat
        </Button>
      </CardContent>
    </Card>
  );
}
