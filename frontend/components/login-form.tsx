'use client';

import { useForm } from '@tanstack/react-form';
import { cn } from 'cn';
import { AlertCircleIcon, Astroid } from 'lucide-react';
import { useRouter, useSearchParams } from 'next/navigation';
import { useEffect, useState } from 'react';
import * as z from 'zod';

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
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
      className={cn('flex flex-col gap-6', className)}
      {...props}
    >
      <Card>
        <CardHeader>
          <div className='mb-2 flex items-center gap-2.5 text-lg font-medium'>
            <span className='flex size-10 items-center justify-center rounded-lg bg-primary text-primary-foreground'>
              <Astroid className='size-5' />
            </span>
            RagDesk
          </div>
          <CardTitle className='font-display'>Sign in to RagDesk</CardTitle>
        </CardHeader>
        <CardContent>
          <form
            onSubmit={(event) => {
              event.preventDefault();
              setFormError(null);
              void form.handleSubmit();
            }}
            noValidate
          >
            <FieldGroup>
              <form.Field
                name='orgSlug'
                children={(field) => {
                  const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid;
                  return (
                    <Field data-invalid={isInvalid}>
                      <FieldLabel htmlFor={field.name}>Organization slug</FieldLabel>
                      <Input
                        id={field.name}
                        name={field.name}
                        autoComplete='organization'
                        required
                        value={field.state.value}
                        onBlur={field.handleBlur}
                        onChange={(event) => field.handleChange(event.target.value)}
                        aria-invalid={isInvalid}
                      />
                      {isInvalid ? (
                        <FieldError errors={fieldErrorMessages(field.state.meta.errors)} />
                      ) : null}
                    </Field>
                  );
                }}
              />
              <form.Field
                name='email'
                children={(field) => {
                  const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid;
                  return (
                    <Field data-invalid={isInvalid}>
                      <FieldLabel htmlFor={field.name}>Email</FieldLabel>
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
                      />
                      {isInvalid ? (
                        <FieldError errors={fieldErrorMessages(field.state.meta.errors)} />
                      ) : null}
                    </Field>
                  );
                }}
              />
              <form.Field
                name='password'
                children={(field) => {
                  const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid;
                  return (
                    <Field data-invalid={isInvalid}>
                      <FieldLabel htmlFor={field.name}>Password</FieldLabel>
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
                      />
                      {isInvalid ? (
                        <FieldError errors={fieldErrorMessages(field.state.meta.errors)} />
                      ) : null}
                    </Field>
                  );
                }}
              />
              {formError ? (
                <Alert variant='destructive'>
                  <AlertCircleIcon />
                  <AlertTitle>Sign-in failed</AlertTitle>
                  <AlertDescription>{formError}</AlertDescription>
                </Alert>
              ) : null}
              <form.Subscribe selector={(state) => state.isSubmitting}>
                {(isSubmitting) => (
                  <Field>
                    <Button
                      type='submit'
                      disabled={isSubmitting}
                      className='w-full'
                    >
                      {isSubmitting ? <Spinner /> : 'Sign in'}
                    </Button>
                  </Field>
                )}
              </form.Subscribe>
            </FieldGroup>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
