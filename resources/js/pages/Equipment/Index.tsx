import { Link } from '@inertiajs/react';

import ConfirmDeleteButton from '@/components/ConfirmDeleteButton';
import DashboardLayout from '@/layouts/DashboardLayout';
import type { EquipmentPageProps } from '@/types';

import { equipmentCategoryLabels } from './categories';

export default function EquipmentIndex({ appName, user, can, equipment }: EquipmentPageProps) {
    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6 flex items-center justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Equipment</h1>
                    <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                        Equipment is what an exercise can use.
                    </p>
                </div>
                {can['equipment.create'] && (
                    <Link
                        href="/dashboard/equipment/create"
                        className="rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-red-500"
                    >
                        Add equipment
                    </Link>
                )}
            </div>

            <div className="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 text-xs uppercase text-gray-500 dark:border-neutral-800 dark:text-neutral-400">
                        <tr>
                            <th className="px-6 py-3 font-medium">Name</th>
                            <th className="px-6 py-3 font-medium">Category</th>
                            <th className="px-6 py-3 font-medium">Description</th>
                            <th className="px-6 py-3 font-medium">Updated</th>
                            <th className="px-6 py-3 text-right font-medium">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {equipment.map((item) => (
                            <tr
                                key={item.id}
                                className="border-b border-gray-100 last:border-0 dark:border-neutral-800"
                            >
                                <td className="px-6 py-3 font-medium">{item.name}</td>
                                <td className="px-6 py-3">
                                    <span className="rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-600 dark:bg-neutral-800 dark:text-neutral-400">
                                        {equipmentCategoryLabels[item.category]}
                                    </span>
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">
                                    {item.description ?? '—'}
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">
                                    {new Date(item.updated_at).toLocaleDateString()}
                                </td>
                                <td className="px-6 py-3">
                                    <div className="flex justify-end gap-2">
                                        {can['equipment.update'] && (
                                            <Link
                                                href={`/dashboard/equipment/${item.id}/edit`}
                                                className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                            >
                                                Edit
                                            </Link>
                                        )}
                                        {can['equipment.delete'] && (
                                            <ConfirmDeleteButton
                                                url={`/dashboard/equipment/${item.id}`}
                                                message={`Delete equipment "${item.name}"?`}
                                            />
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {equipment.length === 0 && (
                            <tr>
                                <td colSpan={5} className="px-6 py-8 text-center text-gray-500 dark:text-neutral-400">
                                    No equipment yet.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </DashboardLayout>
    );
}
