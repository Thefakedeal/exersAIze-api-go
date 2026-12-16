import type { RoleOption } from '@/types';

interface Props {
    roles: RoleOption[];
    selected: number[];
    onChange: (ids: number[]) => void;
}

export default function RoleChecklist({ roles, selected, onChange }: Props) {
    if (roles.length === 0) {
        return <p className="text-sm text-gray-600 dark:text-neutral-400">No roles exist yet.</p>;
    }

    const toggle = (id: number) => {
        onChange(selected.includes(id) ? selected.filter((value) => value !== id) : [...selected, id]);
    };

    return (
        <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
            {roles.map((role) => (
                <label
                    key={role.id}
                    className="flex cursor-pointer items-center gap-2 rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm transition hover:bg-gray-50 dark:border-neutral-700 dark:bg-neutral-900 dark:hover:bg-neutral-800"
                >
                    <input
                        type="checkbox"
                        name="role_ids[]"
                        value={role.id}
                        checked={selected.includes(role.id)}
                        onChange={() => toggle(role.id)}
                        className="h-4 w-4 rounded border-gray-300 text-red-600 focus:ring-red-500 dark:border-neutral-700 dark:bg-neutral-950"
                    />
                    <span className="font-mono text-xs">{role.name}</span>
                </label>
            ))}
        </div>
    );
}
