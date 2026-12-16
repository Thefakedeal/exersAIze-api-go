import DashboardLayout from '@/layouts/DashboardLayout';
import RoleForm from '@/components/RoleForm';
import type { PermissionOption, SharedPageProps } from '@/types';

interface Props extends SharedPageProps {
    permissions: PermissionOption[];
}

export default function RolesCreate({ appName, user, can, permissions }: Props) {
    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">New role</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Choose which permissions this role grants.
                </p>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <RoleForm permissions={permissions} />
            </div>
        </DashboardLayout>
    );
}
