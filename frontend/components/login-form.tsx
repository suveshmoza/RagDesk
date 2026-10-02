'use client';

import { useForm } from '@tanstack/react-form';
import { cn } from 'cn';
import { SparkleIcon } from 'lucide-react';
import { useRouter, useSearchParams } from 'next/navigation';
import { useEffect, useState } from 'react';
import * as z from 'zod';

import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { ApiError } from '@/lib/api';
import { useAuth } from '@/lib/auth-context';
import { safeNextPath } from '@/lib/safe-next';

import { Spinner } from './ui/spinner';

const loginSchema = z.object({
  orgSlug: z.string().min(1, 'Organization slug is required.'),
  email: z.email('Enter a valid email address.'),
  password: z.string().min(1, 'Password is required.'),
});

const inputClassName =
  'h-11 rounded-input border-0 bg-shell px-3.5 text-ink shadow-none outline-none placeholder:text-mute focus-visible:border-transparent focus-visible:ring-0 focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-ring focus-visible:outline-solid aria-invalid:border-transparent aria-invalid:ring-0 aria-invalid:outline-2 aria-invalid:outline-offset-0 aria-invalid:outline-bad aria-invalid:outline-solid dark:bg-shell';

function fieldErrorMessages(errors: ReadonlyArray<unknown>): Array<{ message?: string }> {
  return errors.flatMap((error) => {
    if (typeof error === 'string') {
      return [{ message: error }];
    }
    if (error && typeof error === 'object' && 'message' in error) {
      const message = error.message;
      return typeof message === 'string' ? [{ message }] : [];
    }
    return [];
  });
}

export function LoginForm({ className, ...props }: React.ComponentProps<'div'>) {
  const { login, user, loading } = useAuth();
  const router = useRouter();
  const params = useSearchParams();
  const [formError, setFormError] = useState<string | null>(null);

  const form = useForm({
    defaultValues: {
      orgSlug: 'local',
      email: '',
      password: '',
    },
    validators: {
      onSubmit: loginSchema,
    },
    onSubmit: async ({ value }) => {
      setFormError(null);
      try {
        await login(value.orgSlug.trim(), value.email.trim(), value.password);
        router.replace(safeNextPath(params.get('next')));
      } catch (err) {
        if (err instanceof ApiError) {
          setFormError(err.status === 401 ? 'Invalid credentials.' : err.message);
        } else {
          setFormError('Your sign-in could not be completed. Try again.');
        }
      }
    },
  });

  useEffect(() => {
    if (!loading && user) {
      router.replace(safeNextPath(params.get('next')));
    }
  }, [loading, user, router, params]);

  return (
    <div
      className={cn('rounded-card bg-surf p-6 shadow-card sm:p-7', className)}
      {...props}
    >
      <div className='flex items-center gap-2.5 font-heading text-[19px] font-bold text-ink'>
        <span
          aria-hidden
          className='grid size-8 place-items-center rounded-[10px] bg-grad-logo text-on-grad'
        >
          <SparkleIcon
            strokeWidth={1.7}
            className='size-4'
          />
        </span>
        RagDesk
      </div>
      <h1 className='mt-6 text-[28px] font-bold tracking-[-0.02em]'>Sign in</h1>
      <p className='mt-1.5 text-meta text-mute'>Sign in with your organization slug and account.</p>
      <form
        className='mt-6'
        onSubmit={(event) => {
          event.preventDefault();
          setFormError(null);
          void form.handleSubmit();
        }}
        noValidate
      >
        <FieldGroup className='gap-4'>
          <form.Field name='orgSlug'>
            {(field) => {
              const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid;
              return (
                <Field
                  data-invalid={isInvalid}
                  className='data-[invalid=true]:text-ink'
                >
                  <FieldLabel
                    htmlFor={field.name}
                    className='text-sm font-medium text-ink'
                  >
                    Organization slug
                  </FieldLabel>
                  <Input
                    id={field.name}
                    name={field.name}
                    autoComplete='organization'
                    required
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                    aria-invalid={isInvalid}
                    className={inputClassName}
                  />
                  {isInvalid ? (
                    <FieldError
                      className='text-bad'
                      errors={fieldErrorMessages(field.state.meta.errors)}
                    />
                  ) : null}
                </Field>
              );
            }}
          </form.Field>
          <form.Field name='email'>
            {(field) => {
              const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid;
              return (
                <Field
                  data-invalid={isInvalid}
                  className='data-[invalid=true]:text-ink'
                >
                  <FieldLabel
                    htmlFor={field.name}
                    className='text-sm font-medium text-ink'
                  >
                    Email
                  </FieldLabel>
                  <Input
                    id={field.name}
                    name={field.name}
                    type='email'
                    autoComplete='username'
                    placeholder='admin@local.test'
                    required
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                    aria-invalid={isInvalid}
                    className={inputClassName}
                  />
                  {isInvalid ? (
                    <FieldError
                      className='text-bad'
                      errors={fieldErrorMessages(field.state.meta.errors)}
                    />
                  ) : null}
                </Field>
              );
            }}
          </form.Field>
          <form.Field name='password'>
            {(field) => {
              const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid;
              return (
                <Field
                  data-invalid={isInvalid}
                  className='data-[invalid=true]:text-ink'
                >
                  <FieldLabel
                    htmlFor={field.name}
                    className='text-sm font-medium text-ink'
                  >
                    Password
                  </FieldLabel>
                  <Input
                    id={field.name}
                    name={field.name}
                    type='password'
                    autoComplete='current-password'
                    required
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                    aria-invalid={isInvalid}
                    className={inputClassName}
                  />
                  {isInvalid ? (
                    <FieldError
                      className='text-bad'
                      errors={fieldErrorMessages(field.state.meta.errors)}
                    />
                  ) : null}
                </Field>
              );
            }}
          </form.Field>
          {formError ? (
            <p
              role='alert'
              className='rounded-input bg-bad-bg px-3.5 py-3 text-bad'
            >
              {formError}
            </p>
          ) : null}
          <form.Subscribe selector={(state) => state.isSubmitting}>
            {(isSubmitting) => (
              <Button
                type='submit'
                variant='brand'
                size='cta'
                disabled={isSubmitting}
                className='mt-1 w-full'
              >
                {isSubmitting ? (
                  <>
                    <Spinner />
                    Signing in…
                  </>
                ) : (
                  'Sign in'
                )}
              </Button>
            )}
          </form.Subscribe>
        </FieldGroup>
      </form>
    </div>
  );
}
