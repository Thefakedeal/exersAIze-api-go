import { Link } from '@inertiajs/react';

import DashboardLayout from '@/layouts/DashboardLayout';
import type { SharedPageProps } from '@/types';

export default function Dashboard({ appName, user, can }: SharedPageProps) {
    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-8">
                <p className="text-sm font-medium text-red-600 dark:text-red-400">Welcome back</p>
                <h1 className="mt-1 text-3xl font-semibold tracking-tight">{user.name}</h1>
                <p className="mt-2 text-sm text-gray-600 dark:text-neutral-400">You are signed in as {user.email}.</p>
            </div>

            <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
                <section className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                    <h2 className="text-sm font-medium text-gray-500 dark:text-neutral-400">Account</h2>
                    <p className="mt-3 text-xl font-semibold">{user.name}</p>
                    <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">{user.email}</p>
                </section>

                {(can['roles.view'] || can['permissions.view'] || can['users.view']) && (
                    <section className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                        <h2 className="text-sm font-medium text-gray-500 dark:text-neutral-400">Access control</h2>
                        <div className="mt-3 flex flex-col items-start gap-2">
                            {can['roles.view'] && (
                                <Link
                                    href="/dashboard/roles"
                                    className="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
                                >
                                    Manage roles
                                </Link>
                            )}
                            {can['permissions.view'] && (
                                <Link
                                    href="/dashboard/permissions"
                                    className="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
                                >
                                    Manage permissions
                                </Link>
                            )}
                            {can['users.view'] && (
                                <Link
                                    href="/dashboard/users"
                                    className="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
                                >
                                    Assign user roles
                                </Link>
                            )}
                        </div>
                    </section>
                )}

                {can['equipment.view'] && (
                    <section className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                        <h2 className="text-sm font-medium text-gray-500 dark:text-neutral-400">Equipment</h2>
                        <div className="mt-3 flex flex-col items-start gap-2">
                            <Link
                                href="/dashboard/equipment"
                                className="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
                            >
                                Manage equipment
                            </Link>
                        </div>
                    </section>
                )}

                {(can['exercises.view'] || can['workouts.view']) && (
                    <section className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                        <h2 className="text-sm font-medium text-gray-500 dark:text-neutral-400">Training</h2>
                        <div className="mt-3 flex flex-col items-start gap-2">
                            {can['exercises.view'] && (
                                <Link
                                    href="/dashboard/exercises"
                                    className="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
                                >
                                    Manage exercises
                                </Link>
                            )}
                            {can['workouts.view'] && (
                                <Link
                                    href="/dashboard/workouts"
                                    className="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
                                >
                                    Manage workouts
                                </Link>
                            )}
                        </div>
                    </section>
                )}
            </div>
        </DashboardLayout>
    );
}
