import { Link } from '@inertiajs/react';

import DashboardLayout from '@/layouts/DashboardLayout';
import type { SharedPageProps, UserSummary } from '@/types';

interface Props extends SharedPageProps {
    users: UserSummary[];
}

export default function UsersIndex({ appName, user, can, users }: Props) {
    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Users</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Assign roles to control what each user can do.
                </p>
            </div>

            <div className="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 text-xs uppercase text-gray-500 dark:border-neutral-800 dark:text-neutral-400">
                        <tr>
                            <th className="px-6 py-3 font-medium">Name</th>
                            <th className="px-6 py-3 font-medium">Email</th>
                            <th className="px-6 py-3 font-medium">Roles</th>
                            <th className="px-6 py-3 text-right font-medium">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {users.map((user) => (
                            <tr
                                key={user.id}
                                className="border-b border-gray-100 last:border-0 dark:border-neutral-800"
                            >
                                <td className="px-6 py-3 font-medium">
                                    {user.name}
                                    {user.current && (
                                        <span className="ml-2 rounded-full bg-blue-100 px-2 py-0.5 text-xs font-medium text-blue-700 dark:bg-blue-950 dark:text-blue-400">
                                            You
                                        </span>
                                    )}
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">{user.email}</td>
                                <td className="px-6 py-3">
                                    <div className="flex flex-wrap gap-1">
                                        {user.role_names.length === 0 && (
                                            <span className="text-gray-500 dark:text-neutral-500">—</span>
                                        )}
                                        {user.role_names.map((role) => (
                                            <span
                                                key={role}
                                                className="rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-600 dark:bg-neutral-800 dark:text-neutral-400"
                                            >
                                                {role}
                                            </span>
                                        ))}
                                    </div>
                                </td>
                                <td className="px-6 py-3">
                                    <div className="flex justify-end">
                                        {can['users.update'] && !user.locked_roles && (
                                            <Link
                                                href={`/dashboard/users/${user.id}/edit`}
                                                className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                            >
                                                Edit roles
                                            </Link>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {users.length === 0 && (
                            <tr>
                                <td colSpan={4} className="px-6 py-8 text-center text-gray-500 dark:text-neutral-400">
                                    No users yet.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </DashboardLayout>
    );
}
