import { router } from '@inertiajs/react';

interface Props {
    url: string;
    message: string;
    label?: string;
    disabled?: boolean;
}

export default function ConfirmDeleteButton({ url, message, label = 'Delete', disabled = false }: Props) {
    return (
        <button
            type="button"
            disabled={disabled}
            onClick={() => {
                if (!window.confirm(message)) return;
                router.delete(url, { preserveScroll: true });
            }}
            className="rounded-lg border border-red-300 px-3 py-1.5 text-sm font-medium text-red-600 transition hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-red-800 dark:text-red-400 dark:hover:bg-red-950"
        >
            {label}
        </button>
    );
}
