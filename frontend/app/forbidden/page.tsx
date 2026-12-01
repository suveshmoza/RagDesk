'use client';

import Link from 'next/link';

import { PageHeader } from '@/components/page-header';
import { RequireAuth } from '@/components/RequireAuth';
import { Button } from '@/components/ui/button';

function ForbiddenBody() {
  return (
    <div className='mx-auto flex w-full max-w-lg flex-col gap-6 px-1.5 pb-10'>
      <PageHeader
        title='No access'
        description='This area is for organization admins. Ask an admin if you need to manage documents or embed tokens.'
      />
      <div className='flex flex-wrap gap-2'>
        <Button
          variant='brand'
          size='pill'
          nativeButton={false}
          render={<Link href='/' />}
        >
          Back to chat
        </Button>
        <Button
          variant='surface'
          size='pill'
          nativeButton={false}
          render={<Link href='/dashboard' />}
        >
          Open dashboard
        </Button>
      </div>
    </div>
  );
}

export default function ForbiddenPage() {
  return (
    <RequireAuth>
      <ForbiddenBody />
    </RequireAuth>
  );
}
