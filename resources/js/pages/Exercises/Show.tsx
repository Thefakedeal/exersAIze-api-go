import { Link } from '@inertiajs/react';

import DashboardLayout from '@/layouts/DashboardLayout';
import type { ExerciseShowPageProps } from '@/types';

import { difficultyStyles, labelFor } from './vocabulary';

export default function ExercisesShow({ appName, user, can, exercise, vocabulary }: ExerciseShowPageProps) {
    const secondary = exercise.secondary_muscles.map((muscle) => labelFor(vocabulary.muscles, muscle));

    const detail: { label: string; value: string }[] = [
        { label: 'Exercise type', value: labelFor(vocabulary.exercise_types, exercise.exercise_type) },
        { label: 'Category', value: labelFor(vocabulary.categories, exercise.category) },
        {
            label: 'Tracking options',
            value: exercise.track_options.map((option) => labelFor(vocabulary.track_options, option)).join(', ') || '—',
        },
        { label: 'Primary muscle', value: labelFor(vocabulary.muscles, exercise.primary_muscle) },
        { label: 'Secondary muscles', value: secondary.join(', ') || '—' },
        {
            label: 'Equipment',
            value: exercise.equipment.map((item) => item.name).join(', ') || '—',
        },
    ];

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6 flex items-start justify-between gap-4">
                <div>
                    <Link
                        href="/dashboard/exercises"
                        className="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
                    >
                        ← All exercises
                    </Link>
                    <h1 className="mt-2 text-2xl font-semibold tracking-tight">{exercise.name}</h1>
                    <p className="mt-1 max-w-2xl text-sm text-gray-600 dark:text-neutral-400">
                        {exercise.description ?? 'No description.'}
                    </p>
                </div>
                <div className="flex items-center gap-2">
                    <span
                        className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${difficultyStyles[exercise.difficulty]}`}
                    >
                        {labelFor(vocabulary.difficulties, exercise.difficulty)}
                    </span>
                    {can['exercises.update'] && (
                        <Link
                            href={`/dashboard/exercises/${exercise.uuid}/edit`}
                            className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                        >
                            Edit
                        </Link>
                    )}
                </div>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <dl className="grid gap-x-6 gap-y-4 sm:grid-cols-2 lg:grid-cols-3">
                    {detail.map((row) => (
                        <div key={row.label}>
                            <dt className="text-xs font-medium uppercase text-gray-500 dark:text-neutral-400">
                                {row.label}
                            </dt>
                            <dd className="mt-1 text-sm text-gray-900 dark:text-neutral-100">{row.value}</dd>
                        </div>
                    ))}
                    <div>
                        <dt className="text-xs font-medium uppercase text-gray-500 dark:text-neutral-400">Created</dt>
                        <dd className="mt-1 text-sm text-gray-900 dark:text-neutral-100">
                            {new Date(exercise.created_at).toLocaleString()}
                        </dd>
                    </div>
                    <div>
                        <dt className="text-xs font-medium uppercase text-gray-500 dark:text-neutral-400">Updated</dt>
                        <dd className="mt-1 text-sm text-gray-900 dark:text-neutral-100">
                            {new Date(exercise.updated_at).toLocaleString()}
                        </dd>
                    </div>
                </dl>
            </div>
        </DashboardLayout>
    );
}
