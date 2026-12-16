import { useForm } from '@inertiajs/react';

import DashboardLayout from '@/layouts/DashboardLayout';
import type { SharedPageProps } from '@/types';

interface Props extends SharedPageProps {
    permission: {
        id: number;
        name: string;
    };
}

export default function PermissionsEdit({ appName, user, can, permission }: Props) {
    const { data, setData, put, processing, errors } = useForm({ name: permission.name });

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Edit permission</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Renaming a permission takes effect immediately for every role that uses it.
                </p>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        put(`/dashboard/permissions/${permission.id}`);
                    }}
                    className="flex flex-col gap-6"
                >
                    <div className="flex flex-col gap-2">
                        <label htmlFor="name" className="text-sm font-medium">
                            Permission name
                        </label>
                        <input
                            id="name"
                            type="text"
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            required
                            maxLength={191}
                            className="w-full max-w-md rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                            aria-invalid={Boolean(errors.name)}
                        />
                        {errors.name && (
                            <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                                {errors.name}
                            </p>
                        )}
                    </div>

                    <button
                        type="submit"
                        disabled={processing}
                        className="flex w-full max-w-md items-center justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-red-500 disabled:cursor-not-allowed disabled:opacity-60"
                    >
                        {processing ? 'Saving...' : 'Save permission'}
                    </button>
                </form>
            </div>
        </DashboardLayout>
    );
}
