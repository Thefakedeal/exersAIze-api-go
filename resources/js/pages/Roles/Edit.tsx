import DashboardLayout from '@/layouts/DashboardLayout';
import RoleForm from '@/components/RoleForm';
import type { PermissionOption, SharedPageProps } from '@/types';

interface Props extends SharedPageProps {
    role: {
        id: number;
        name: string;
        permission_ids: number[];
    };
    permissions: PermissionOption[];
}

export default function RolesEdit({ appName, user, can, role, permissions }: Props) {
    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Edit role</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Update the name or change which permissions this role grants.
                </p>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <RoleForm role={role} permissions={permissions} />
            </div>
        </DashboardLayout>
    );
}
