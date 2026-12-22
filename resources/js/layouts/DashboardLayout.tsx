import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedPageProps } from '@/types';

interface Props extends SharedPageProps {
    children: ReactNode;
}

export default function DashboardLayout({ appName, user, can, children }: Props) {
    const toast = usePage().flash.toast;

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900 dark:bg-neutral-950 dark:text-neutral-100">
            <header className="border-b border-gray-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
                <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-6">
                    <div className="flex items-center gap-6">
                        <Link href="/dashboard" className="flex items-center gap-3">
                            <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-red-600 text-sm font-semibold text-white">
                                {appName.charAt(0).toUpperCase()}
                            </div>
                            <span className="font-semibold tracking-tight">{appName}</span>
                        </Link>

                        <nav className="flex items-center gap-1 text-sm">
                            <Link
                                href="/dashboard"
                                className="rounded-lg px-3 py-2 font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                            >
                                Dashboard
                            </Link>
                            {can['roles.view'] && (
                                <Link
                                    href="/dashboard/roles"
                                    className="rounded-lg px-3 py-2 font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                                >
                                    Roles
                                </Link>
                            )}
                            {can['permissions.view'] && (
                                <Link
                                    href="/dashboard/permissions"
                                    className="rounded-lg px-3 py-2 font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                                >
                                    Permissions
                                </Link>
                            )}
                            {can['users.view'] && (
                                <Link
                                    href="/dashboard/users"
                                    className="rounded-lg px-3 py-2 font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                                >
                                    Users
                                </Link>
                            )}
                            {can['equipment.view'] && (
                                <Link
                                    href="/dashboard/equipment"
                                    className="rounded-lg px-3 py-2 font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                                >
                                    Equipment
                                </Link>
                            )}
                            {can['exercises.view'] && (
                                <Link
                                    href="/dashboard/exercises"
                                    className="rounded-lg px-3 py-2 font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                                >
                                    Exercises
                                </Link>
                            )}
                            {can['workouts.view'] && (
                                <Link
                                    href="/dashboard/workouts"
                                    className="rounded-lg px-3 py-2 font-medium text-gray-600 transition hover:bg-gray-100 hover:text-gray-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                                >
                                    Workouts
                                </Link>
                            )}
                        </nav>
                    </div>

                    <div className="flex items-center gap-3">
                        <span className="hidden text-sm text-gray-600 sm:inline dark:text-neutral-400">
                            {user.email}
                        </span>
                        <Form action="/logout" method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg border border-gray-300 bg-white px-4 py-2 text-sm font-medium transition hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-neutral-700 dark:bg-neutral-900 dark:hover:bg-neutral-800"
                                >
                                    {processing ? 'Signing out...' : 'Sign out'}
                                </button>
                            )}
                        </Form>
                    </div>
                </div>
            </header>

            <main className="mx-auto max-w-6xl px-6 py-10">
                {typeof toast === 'string' && toast !== '' && (
                    <div
                        role="status"
                        className="mb-6 rounded-xl border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800 dark:border-green-900 dark:bg-green-950 dark:text-green-300"
                    >
                        {toast}
                    </div>
                )}
                {children}
            </main>
        </div>
    );
}
