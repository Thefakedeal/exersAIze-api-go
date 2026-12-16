import { useForm } from '@inertiajs/react';

import PermissionChecklist from '@/components/PermissionChecklist';
import type { PermissionOption } from '@/types';

interface Props {
    role?: {
        id: number;
        name: string;
        permission_ids: number[];
    };
    permissions: PermissionOption[];
}

export default function RoleForm({ role, permissions }: Props) {
    const { data, setData, post, put, processing, errors } = useForm({
        name: role?.name ?? '',
        permission_ids: role?.permission_ids ?? [],
    });

    const submit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (role) {
            put(`/dashboard/roles/${role.id}`);
        } else {
            post('/dashboard/roles');
        }
    };

    return (
        <form onSubmit={submit} className="flex flex-col gap-6">
            <div className="flex flex-col gap-2">
                <label htmlFor="name" className="text-sm font-medium">
                    Role name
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

            <div className="flex flex-col gap-2">
                <span className="text-sm font-medium">Permissions</span>
                <PermissionChecklist
                    permissions={permissions}
                    selected={data.permission_ids}
                    onChange={(ids) => setData('permission_ids', ids)}
                />
                {errors.permission_ids && (
                    <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                        {errors.permission_ids}
                    </p>
                )}
            </div>

            <button
                type="submit"
                disabled={processing}
                className="flex w-full max-w-md items-center justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-red-500 disabled:cursor-not-allowed disabled:opacity-60"
            >
                {processing ? 'Saving...' : role ? 'Save role' : 'Create role'}
            </button>
        </form>
    );
}
