import { Suspense } from 'react';

import { LoginForm } from '@/components/login-form';
import { Spinner } from '@/components/ui/spinner';

export default function LoginPage() {
  return (
    <div className='flex min-h-svh w-full items-center justify-center p-6 md:p-10 bg-background'>
      <div className='w-full max-w-sm'>
        <Suspense
          fallback={
            <p className='flex items-center justify-center gap-2 text-sm text-muted-foreground'>
              <Spinner />
              Loading…
            </p>
          }
        >
          <LoginForm />
        </Suspense>
      </div>
    </div>
  );
}
