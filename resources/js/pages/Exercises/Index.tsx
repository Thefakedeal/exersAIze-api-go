import { Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState, type FormEvent } from 'react';

import ConfirmDeleteButton from '@/components/ConfirmDeleteButton';
import DashboardLayout from '@/layouts/DashboardLayout';
import type { ExerciseFilters, ExerciseIndexPageProps } from '@/types';

import { difficultyStyles, labelFor } from './vocabulary';

export default function ExercisesIndex({ appName, user, can, exercises, filters, vocabulary }: ExerciseIndexPageProps) {
    const [search, setSearch] = useState(filters.search);
    const [type, setType] = useState(filters.type);
    const [difficulty, setDifficulty] = useState(filters.difficulty);

    // The filters this page last asked the server for, so a response can be told
    // apart from filters that arrive from outside (pagination, back/forward).
    const requested = useRef(filters);

    useEffect(() => {
        const current = requested.current;
        if (
            filters.search === current.search &&
            filters.type === current.type &&
            filters.difficulty === current.difficulty
        ) {
            return;
        }

        requested.current = filters;
        setSearch(filters.search);
        setType(filters.type);
        setDifficulty(filters.difficulty);
    }, [filters]);

    const changed = (next: ExerciseFilters) =>
        next.search !== requested.current.search ||
        next.type !== requested.current.type ||
        next.difficulty !== requested.current.difficulty;

    const apply = (next: ExerciseFilters) => {
        requested.current = next;

        const params: Record<string, string> = {};
        for (const [key, value] of Object.entries(next)) {
            if (value !== '') {
                params[key] = value;
            }
        }

        router.get('/dashboard/exercises', params, { preserveState: true, preserveScroll: true });
    };

    // Query as the filters change: immediately for the selects, and once typing
    // settles for the search box.
    useEffect(() => {
        const next = { search, type, difficulty };
        if (!changed(next)) {
            return;
        }

        const timer = setTimeout(() => apply(next), 300);
        return () => clearTimeout(timer);
    }, [search, type, difficulty]);

    const changeType = (value: string) => {
        setType(value);
        apply({ search, type: value, difficulty });
    };

    const changeDifficulty = (value: string) => {
        setDifficulty(value);
        apply({ search, type, difficulty: value });
    };

    const submit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();

        const next = { search, type, difficulty };
        if (changed(next)) {
            apply(next);
        }
    };

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6 flex items-center justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Exercises</h1>
                    <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                        The exercises every routine can reference.
                    </p>
                </div>
                {can['exercises.create'] && (
                    <Link
                        href="/dashboard/exercises/create"
                        className="rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-red-500"
                    >
                        Add exercise
                    </Link>
                )}
            </div>

            <form onSubmit={submit} className="mb-6 flex flex-wrap items-end gap-3">
                <div className="flex flex-col gap-1">
                    <label htmlFor="search" className="text-sm font-medium">
                        Search
                    </label>
                    <input
                        id="search"
                        type="search"
                        value={search}
                        onChange={(event) => setSearch(event.target.value)}
                        placeholder="Search by name"
                        className="w-56 rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                    />
                </div>

                <div className="flex flex-col gap-1">
                    <label htmlFor="type" className="text-sm font-medium">
                        Type
                    </label>
                    <select
                        id="type"
                        value={type}
                        onChange={(event) => changeType(event.target.value)}
                        className="w-44 rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                    >
                        <option value="">All types</option>
                        {vocabulary.exercise_types.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                </div>

                <div className="flex flex-col gap-1">
                    <label htmlFor="difficulty" className="text-sm font-medium">
                        Difficulty
                    </label>
                    <select
                        id="difficulty"
                        value={difficulty}
                        onChange={(event) => changeDifficulty(event.target.value)}
                        className="w-44 rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                    >
                        <option value="">All difficulties</option>
                        {vocabulary.difficulties.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                </div>
            </form>

            <div className="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 text-xs uppercase text-gray-500 dark:border-neutral-800 dark:text-neutral-400">
                        <tr>
                            <th className="px-6 py-3 font-medium">Name</th>
                            <th className="px-6 py-3 font-medium">Type</th>
                            <th className="px-6 py-3 font-medium">Category</th>
                            <th className="px-6 py-3 font-medium">Difficulty</th>
                            <th className="px-6 py-3 font-medium">Equipment</th>
                            <th className="px-6 py-3 text-right font-medium">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {exercises.data.map((exercise) => (
                            <tr
                                key={exercise.id}
                                className="border-b border-gray-100 last:border-0 dark:border-neutral-800"
                            >
                                <td className="px-6 py-3 font-medium">
                                    <Link
                                        href={`/dashboard/exercises/${exercise.id}`}
                                        className="transition hover:text-red-600 hover:underline"
                                    >
                                        {exercise.name}
                                    </Link>
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">
                                    {labelFor(vocabulary.exercise_types, exercise.exercise_type)}
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">
                                    {labelFor(vocabulary.categories, exercise.category)}
                                </td>
                                <td className="px-6 py-3">
                                    <span
                                        className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${difficultyStyles[exercise.difficulty]}`}
                                    >
                                        {labelFor(vocabulary.difficulties, exercise.difficulty)}
                                    </span>
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">
                                    {exercise.equipment.map((item) => item.name).join(', ') || '—'}
                                </td>
                                <td className="px-6 py-3">
                                    <div className="flex justify-end gap-2">
                                        {can['exercises.update'] && (
                                            <Link
                                                href={`/dashboard/exercises/${exercise.id}/edit`}
                                                className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                            >
                                                Edit
                                            </Link>
                                        )}
                                        {can['exercises.delete'] && (
                                            <ConfirmDeleteButton
                                                url={`/dashboard/exercises/${exercise.id}`}
                                                message={`Delete exercise "${exercise.name}"?`}
                                            />
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {exercises.data.length === 0 && (
                            <tr>
                                <td colSpan={6} className="px-6 py-8 text-center text-gray-500 dark:text-neutral-400">
                                    No exercises match these filters.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>

            {exercises.last_page > 1 && (
                <nav className="mt-4 flex items-center gap-1" aria-label="Pagination">
                    {exercises.links.map((link, index) =>
                        link.url ? (
                            <Link
                                key={index}
                                href={link.url}
                                className={
                                    link.active
                                        ? 'rounded-lg bg-red-600 px-3 py-1.5 text-sm font-semibold text-white'
                                        : 'rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-600 transition hover:bg-gray-50 dark:border-neutral-700 dark:text-neutral-400 dark:hover:bg-neutral-800'
                                }
                                dangerouslySetInnerHTML={{ __html: link.label }}
                            />
                        ) : (
                            <span
                                key={index}
                                className="px-3 py-1.5 text-sm text-gray-400 dark:text-neutral-500"
                                dangerouslySetInnerHTML={{ __html: link.label }}
                            />
                        ),
                    )}
                </nav>
            )}
        </DashboardLayout>
    );
}
