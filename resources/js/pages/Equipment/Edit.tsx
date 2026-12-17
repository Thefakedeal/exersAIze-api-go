import { useForm } from '@inertiajs/react';

import DashboardLayout from '@/layouts/DashboardLayout';
import type { EquipmentSummary, SharedPageProps } from '@/types';

import { equipmentCategoryOptions } from './categories';

interface Props extends SharedPageProps {
    equipment: EquipmentSummary;
}

export default function EquipmentEdit({ appName, user, can, equipment }: Props) {
    const { data, setData, put, processing, errors } = useForm<{ name: string; category: string; description: string }>(
        {
            name: equipment.name,
            category: equipment.category,
            description: equipment.description ?? '',
        },
    );

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Edit equipment</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Equipment names must stay unique across the catalog.
                </p>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        put(`/dashboard/equipment/${equipment.id}`);
                    }}
                    className="flex flex-col gap-6"
                >
                    <div className="flex flex-col gap-2">
                        <label htmlFor="name" className="text-sm font-medium">
                            Name
                        </label>
                        <input
                            id="name"
                            type="text"
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            required
                            maxLength={255}
                            className="w-full max-w-md rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                            aria-invalid={Boolean(errors.name)}
                        />
                        {errors.name && (
                            <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                                {errors.name}
                            </p>
                        )}
                    </div>

                    <div className="flex flex-col gap-2">
                        <label htmlFor="category" className="text-sm font-medium">
                            Category
                        </label>
                        <select
                            id="category"
                            value={data.category}
                            onChange={(event) => setData('category', event.target.value)}
                            required
                            className="w-full max-w-md rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                            aria-invalid={Boolean(errors.category)}
                        >
                            {equipmentCategoryOptions.map(({ value, label }) => (
                                <option key={value} value={value}>
                                    {label}
                                </option>
                            ))}
                        </select>
                        {errors.category && (
                            <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                                {errors.category}
                            </p>
                        )}
                    </div>

                    <div className="flex flex-col gap-2">
                        <label htmlFor="description" className="text-sm font-medium">
                            Description
                        </label>
                        <textarea
                            id="description"
                            value={data.description}
                            onChange={(event) => setData('description', event.target.value)}
                            maxLength={1000}
                            rows={4}
                            className="w-full max-w-md rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                            aria-invalid={Boolean(errors.description)}
                        />
                        {errors.description && (
                            <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                                {errors.description}
                            </p>
                        )}
                    </div>

                    <button
                        type="submit"
                        disabled={processing}
                        className="flex w-full max-w-md items-center justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-red-500 disabled:cursor-not-allowed disabled:opacity-60"
                    >
                        {processing ? 'Saving...' : 'Save equipment'}
                    </button>
                </form>
            </div>
        </DashboardLayout>
    );
}
