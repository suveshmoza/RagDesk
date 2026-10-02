import { Suspense } from 'react';

import { LoginForm } from '@/components/login-form';
import { Spinner } from '@/components/ui/spinner';

export default function LoginPage() {
  return (
    <div className='flex min-h-svh items-center justify-center px-5 py-8'>
      <div className='w-full max-w-md'>
        <Suspense
          fallback={
            <p className='flex items-center justify-center gap-2 text-sm text-mute'>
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
