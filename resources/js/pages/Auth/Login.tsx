import { Form, Head } from '@inertiajs/react';

interface Props {
    appName: string;
}

interface LoginForm {
    email: string;
    password: string;
    remember: boolean;
}

export default function Login({ appName }: Props) {
    return (
        <>
            <Head title="Sign in" />

            <div className="flex min-h-screen items-center justify-center bg-gray-50 px-6 py-12 text-gray-900 dark:bg-neutral-950 dark:text-neutral-100">
                <main className="w-full max-w-md">
                    <div className="mb-8 text-center">
                        <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-red-600 text-lg font-semibold text-white">
                            {appName.charAt(0).toUpperCase()}
                        </div>
                        <h1 className="text-2xl font-semibold tracking-tight">Sign in to {appName}</h1>
                        <p className="mt-2 text-sm text-gray-600 dark:text-neutral-400">
                            Enter your credentials to access your dashboard.
                        </p>
                    </div>

                    <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                        <Form<LoginForm> action="/login" method="post" className="flex flex-col gap-5">
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-col gap-2">
                                        <label htmlFor="email" className="text-sm font-medium">
                                            Email address
                                        </label>
                                        <input
                                            id="email"
                                            name="email"
                                            type="email"
                                            autoComplete="email"
                                            required
                                            defaultValue=""
                                            className="w-full rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                                            aria-invalid={Boolean(errors.email)}
                                        />
                                        {errors.email && (
                                            <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                                                {errors.email}
                                            </p>
                                        )}
                                    </div>

                                    <div className="flex flex-col gap-2">
                                        <label htmlFor="password" className="text-sm font-medium">
                                            Password
                                        </label>
                                        <input
                                            id="password"
                                            name="password"
                                            type="password"
                                            autoComplete="current-password"
                                            required
                                            defaultValue=""
                                            className="w-full rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                                            aria-invalid={Boolean(errors.password)}
                                        />
                                        {errors.password && (
                                            <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                                                {errors.password}
                                            </p>
                                        )}
                                    </div>

                                    <label
                                        htmlFor="remember"
                                        className="flex items-center gap-2 text-sm text-gray-600 dark:text-neutral-400"
                                    >
                                        <input
                                            id="remember"
                                            name="remember"
                                            type="checkbox"
                                            value="1"
                                            className="h-4 w-4 rounded border-gray-300 text-red-600 focus:ring-red-500 dark:border-neutral-700 dark:bg-neutral-950"
                                        />
                                        Remember me
                                    </label>

                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="mt-1 flex w-full items-center justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-red-500 focus:outline-none focus:ring-2 focus:ring-red-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60 dark:focus:ring-offset-neutral-900"
                                    >
                                        {processing ? 'Signing in...' : 'Sign in'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>
                </main>
            </div>
        </>
    );
}
