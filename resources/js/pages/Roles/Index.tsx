import { Link } from '@inertiajs/react';

import ConfirmDeleteButton from '@/components/ConfirmDeleteButton';
import DashboardLayout from '@/layouts/DashboardLayout';
import type { RoleSummary, SharedPageProps } from '@/types';

interface Props extends SharedPageProps {
    roles: RoleSummary[];
}

export default function RolesIndex({ appName, user, can, roles }: Props) {
    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6 flex items-center justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Roles</h1>
                    <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                        Roles group permissions and are assigned to users.
                    </p>
                </div>
                {can['roles.create'] && (
                    <Link
                        href="/dashboard/roles/create"
                        className="rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-red-500"
                    >
                        New role
                    </Link>
                )}
            </div>

            <div className="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 text-xs uppercase text-gray-500 dark:border-neutral-800 dark:text-neutral-400">
                        <tr>
                            <th className="px-6 py-3 font-medium">Name</th>
                            <th className="px-6 py-3 font-medium">Status</th>
                            <th className="px-6 py-3 text-right font-medium">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {roles.map((role) => (
                            <tr
                                key={role.id}
                                className="border-b border-gray-100 last:border-0 dark:border-neutral-800"
                            >
                                <td className="px-6 py-3 font-medium">{role.name}</td>
                                <td className="px-6 py-3">
                                    {role.locked ? (
                                        <span className="rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-600 dark:bg-neutral-800 dark:text-neutral-400">
                                            System
                                        </span>
                                    ) : (
                                        <span className="rounded-full bg-green-100 px-2.5 py-0.5 text-xs font-medium text-green-700 dark:bg-green-950 dark:text-green-400">
                                            Custom
                                        </span>
                                    )}
                                </td>
                                <td className="px-6 py-3">
                                    <div className="flex justify-end gap-2">
                                        {!role.locked && can['roles.update'] && (
                                            <Link
                                                href={`/dashboard/roles/${role.id}/edit`}
                                                className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                            >
                                                Edit
                                            </Link>
                                        )}
                                        {!role.locked && can['roles.delete'] && (
                                            <ConfirmDeleteButton
                                                url={`/dashboard/roles/${role.id}`}
                                                message={`Delete role "${role.name}"? Users assigned to it will lose its permissions.`}
                                            />
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {roles.length === 0 && (
                            <tr>
                                <td colSpan={3} className="px-6 py-8 text-center text-gray-500 dark:text-neutral-400">
                                    No roles yet.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </DashboardLayout>
    );
}
