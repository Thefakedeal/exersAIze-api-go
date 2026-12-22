import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import DashboardLayout from '@/layouts/DashboardLayout';
import type { WorkoutExerciseItem, WorkoutShowPageProps } from '@/types';

import { labelFor, workoutDifficultyStyles } from './vocabulary';

export default function WorkoutsShow({
    appName,
    user,
    can,
    workout,
    exercise_options,
    vocabulary,
}: WorkoutShowPageProps) {
    const { errors } = usePage().props;
    const exerciseError: string | undefined = errors.exercise_ids;

    const [ordered, setOrdered] = useState<WorkoutExerciseItem[]>(workout.exercises);
    const [query, setQuery] = useState('');
    const [selected, setSelected] = useState<string[]>([]);
    const dragIndex = useRef<number | null>(null);

    const canUpdate = Boolean(can['workouts.update']);

    // Every mutation redirects back here, so the persisted order is what the
    // page settles on after the server answers.
    useEffect(() => {
        setOrdered(workout.exercises);
    }, [workout.exercises]);

    const assigned = new Set(ordered.map((item) => item.uuid));
    const needle = query.trim().toLowerCase();
    const candidates = exercise_options.filter((option) => {
        if (assigned.has(option.id)) {
            return false;
        }
        if (!needle) {
            return true;
        }

        return (
            option.name.toLowerCase().includes(needle) ||
            option.primary_muscle.includes(needle) ||
            labelFor(vocabulary.muscles, option.primary_muscle).toLowerCase().includes(needle)
        );
    });

    const toggle = (id: string) => {
        setSelected((current) => (current.includes(id) ? current.filter((item) => item !== id) : [...current, id]));
    };

    const assign = () => {
        router.post(
            `/dashboard/workouts/${workout.uuid}/exercises`,
            { exercise_ids: selected },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setSelected([]);
                    setQuery('');
                },
            },
        );
    };

    const persist = (next: WorkoutExerciseItem[]) => {
        setOrdered(next);
        router.put(
            `/dashboard/workouts/${workout.uuid}/exercises`,
            { exercise_ids: next.map((item) => item.uuid) },
            { preserveScroll: true },
        );
    };

    const move = (from: number, to: number) => {
        if (from === to || from < 0 || to < 0 || to >= ordered.length) {
            return;
        }

        const next = [...ordered];
        const [moved] = next.splice(from, 1);
        next.splice(to, 0, moved);
        persist(next);
    };

    const detail: { label: string; value: string }[] = [
        { label: 'Category', value: workout.category ? labelFor(vocabulary.categories, workout.category) : '—' },
        {
            label: 'Duration',
            value: workout.estimated_duration === null ? '—' : `${workout.estimated_duration} min`,
        },
        { label: 'Exercises', value: String(workout.exercise_count ?? ordered.length) },
        { label: 'Notes', value: workout.notes ?? '—' },
    ];

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6 flex items-start justify-between gap-4">
                <div>
                    <Link
                        href="/dashboard/workouts"
                        className="text-sm font-medium text-red-600 hover:underline dark:text-red-400"
                    >
                        ← All workouts
                    </Link>
                    <h1 className="mt-2 text-2xl font-semibold tracking-tight">{workout.name}</h1>
                    <p className="mt-1 max-w-2xl text-sm text-gray-600 dark:text-neutral-400">
                        {workout.description ?? 'No description.'}
                    </p>
                </div>
                <div className="flex items-center gap-2">
                    <span
                        className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${workoutDifficultyStyles[workout.difficulty]}`}
                    >
                        {labelFor(vocabulary.difficulties, workout.difficulty)}
                    </span>
                    {canUpdate && (
                        <Link
                            href={`/dashboard/workouts/${workout.uuid}/edit`}
                            className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                        >
                            Edit
                        </Link>
                    )}
                </div>
            </div>

            <div className="mb-6 rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <dl className="grid gap-x-6 gap-y-4 sm:grid-cols-2 lg:grid-cols-4">
                    {detail.map((row) => (
                        <div key={row.label}>
                            <dt className="text-xs font-medium uppercase text-gray-500 dark:text-neutral-400">
                                {row.label}
                            </dt>
                            <dd className="mt-1 text-sm text-gray-900 dark:text-neutral-100">{row.value}</dd>
                        </div>
                    ))}
                </dl>
            </div>

            {canUpdate && (
                <div className="mb-6 rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                    <h2 className="text-sm font-semibold">Add exercises</h2>
                    <p className="mt-1 text-xs text-gray-500 dark:text-neutral-400">
                        Pick system exercises to append to the end of this workout.
                    </p>

                    <input
                        type="search"
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        placeholder="Search by name or muscle"
                        className="mt-3 w-full max-w-md rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                    />

                    <div className="mt-3 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                        {candidates.map((option) => (
                            <label
                                key={option.id}
                                className="flex cursor-pointer items-center gap-2 rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm transition hover:bg-gray-50 dark:border-neutral-700 dark:bg-neutral-900 dark:hover:bg-neutral-800"
                            >
                                <input
                                    type="checkbox"
                                    checked={selected.includes(option.id)}
                                    onChange={() => toggle(option.id)}
                                    className="h-4 w-4 rounded border-gray-300 text-red-600 focus:ring-red-500 dark:border-neutral-700 dark:bg-neutral-950"
                                />
                                <span>{option.name}</span>
                                <span className="ml-auto text-xs text-gray-500 dark:text-neutral-400">
                                    {labelFor(vocabulary.muscles, option.primary_muscle)}
                                </span>
                            </label>
                        ))}
                        {candidates.length === 0 && (
                            <p className="text-sm text-gray-500 dark:text-neutral-400">
                                No system exercises are left to add.
                            </p>
                        )}
                    </div>

                    <button
                        type="button"
                        onClick={assign}
                        disabled={selected.length === 0}
                        className="mt-4 rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-red-500 disabled:cursor-not-allowed disabled:opacity-60"
                    >
                        Add {selected.length > 0 ? `${selected.length} ` : ''}exercise
                        {selected.length === 1 ? '' : 's'}
                    </button>

                    {exerciseError && (
                        <p role="alert" className="mt-3 text-sm text-red-600 dark:text-red-400">
                            {exerciseError}
                        </p>
                    )}
                </div>
            )}

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <div className="flex items-center justify-between gap-4">
                    <h2 className="text-sm font-semibold">Exercises in order</h2>
                    <span className="text-xs text-gray-500 dark:text-neutral-400">{ordered.length} total</span>
                </div>

                {exerciseError && (
                    <p role="alert" className="mt-3 text-sm text-red-600 dark:text-red-400">
                        {exerciseError}
                    </p>
                )}

                <ol className="mt-4 flex flex-col gap-2">
                    {ordered.map((item, index) => (
                        <li
                            key={item.uuid}
                            draggable={canUpdate}
                            onDragStart={() => {
                                dragIndex.current = index;
                            }}
                            onDragOver={(event) => {
                                if (canUpdate) {
                                    event.preventDefault();
                                }
                            }}
                            onDrop={(event) => {
                                event.preventDefault();
                                const from = dragIndex.current;
                                dragIndex.current = null;
                                if (from === null) {
                                    return;
                                }
                                move(from, index);
                            }}
                            className="flex items-center gap-3 rounded-lg border border-gray-200 bg-white px-4 py-3 dark:border-neutral-800 dark:bg-neutral-950"
                        >
                            <span className="w-6 text-center text-xs font-medium text-gray-500 dark:text-neutral-400">
                                {index + 1}
                            </span>
                            <div className="min-w-0 flex-1">
                                <p className="truncate text-sm font-medium">{item.name}</p>
                                <p className="text-xs text-gray-500 dark:text-neutral-400">
                                    {labelFor(vocabulary.muscles, item.primary_muscle)}
                                </p>
                            </div>

                            {canUpdate && (
                                <div className="flex items-center gap-1">
                                    <button
                                        type="button"
                                        onClick={() => move(index, index - 1)}
                                        disabled={index === 0}
                                        aria-label={`Move ${item.name} up`}
                                        className="rounded-lg border border-gray-300 px-2.5 py-1.5 text-sm transition hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-40 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                    >
                                        ↑
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => move(index, index + 1)}
                                        disabled={index === ordered.length - 1}
                                        aria-label={`Move ${item.name} down`}
                                        className="rounded-lg border border-gray-300 px-2.5 py-1.5 text-sm transition hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-40 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                    >
                                        ↓
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() =>
                                            router.delete(
                                                `/dashboard/workouts/${workout.uuid}/exercises/${item.uuid}`,
                                                { preserveScroll: true },
                                            )
                                        }
                                        className="ml-1 rounded-lg border border-red-300 px-3 py-1.5 text-sm font-medium text-red-600 transition hover:bg-red-50 dark:border-red-800 dark:text-red-400 dark:hover:bg-red-950"
                                    >
                                        Remove
                                    </button>
                                </div>
                            )}
                        </li>
                    ))}
                    {ordered.length === 0 && (
                        <li className="px-1 py-3 text-sm text-gray-500 dark:text-neutral-400">
                            This workout has no exercises yet.
                        </li>
                    )}
                </ol>
            </div>
        </DashboardLayout>
    );
}
