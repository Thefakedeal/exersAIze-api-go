import { Link } from '@inertiajs/react';

import ConfirmDeleteButton from '@/components/ConfirmDeleteButton';
import DashboardLayout from '@/layouts/DashboardLayout';
import type { SharedPageProps } from '@/types';

interface Props extends SharedPageProps {
    permissions: { id: number; name: string }[];
}

export default function PermissionsIndex({ appName, user, can, permissions }: Props) {
    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6 flex items-center justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Permissions</h1>
                    <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                        Permissions are specific abilities your app checks for.
                    </p>
                </div>
                {can['permissions.create'] && (
                    <Link
                        href="/dashboard/permissions/create"
                        className="rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-red-500"
                    >
                        New permission
                    </Link>
                )}
            </div>

            <div className="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 text-xs uppercase text-gray-500 dark:border-neutral-800 dark:text-neutral-400">
                        <tr>
                            <th className="px-6 py-3 font-medium">Name</th>
                            <th className="px-6 py-3 text-right font-medium">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {permissions.map((permission) => (
                            <tr
                                key={permission.id}
                                className="border-b border-gray-100 last:border-0 dark:border-neutral-800"
                            >
                                <td className="px-6 py-3 font-mono text-xs">{permission.name}</td>
                                <td className="px-6 py-3">
                                    <div className="flex justify-end gap-2">
                                        {can['permissions.update'] && (
                                            <Link
                                                href={`/dashboard/permissions/${permission.id}/edit`}
                                                className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                            >
                                                Edit
                                            </Link>
                                        )}
                                        {can['permissions.delete'] && (
                                            <ConfirmDeleteButton
                                                url={`/dashboard/permissions/${permission.id}`}
                                                message={`Delete permission "${permission.name}"? Roles and users that have it will lose it immediately.`}
                                            />
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {permissions.length === 0 && (
                            <tr>
                                <td colSpan={2} className="px-6 py-8 text-center text-gray-500 dark:text-neutral-400">
                                    No permissions yet.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </DashboardLayout>
    );
}
