import { useForm } from '@inertiajs/react';

import DashboardLayout from '@/layouts/DashboardLayout';
import RoleChecklist from '@/components/RoleChecklist';
import type { RoleOption, SharedPageProps } from '@/types';

interface Props extends SharedPageProps {
    editingUser: {
        id: number;
        name: string;
        email: string;
    };
    roles: RoleOption[];
    selectedRoleIDs: number[];
}

export default function UsersEdit({ appName, user, can, editingUser, roles, selectedRoleIDs }: Props) {
    const { data, setData, put, processing, errors } = useForm({
        role_ids: selectedRoleIDs,
    });

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Edit roles</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Choose which roles {editingUser.name} ({editingUser.email}) has.
                </p>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        put(`/dashboard/users/${editingUser.id}`);
                    }}
                    className="flex flex-col gap-6"
                >
                    <div className="flex flex-col gap-2">
                        <span className="text-sm font-medium">Roles</span>
                        <RoleChecklist
                            roles={roles}
                            selected={data.role_ids}
                            onChange={(ids) => setData('role_ids', ids)}
                        />
                        {errors.role_ids && (
                            <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                                {errors.role_ids}
                            </p>
                        )}
                    </div>

                    <button
                        type="submit"
                        disabled={processing}
                        className="flex w-full max-w-md items-center justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-red-500 disabled:cursor-not-allowed disabled:opacity-60"
                    >
                        {processing ? 'Saving...' : 'Save roles'}
                    </button>
                </form>
            </div>
        </DashboardLayout>
    );
}
