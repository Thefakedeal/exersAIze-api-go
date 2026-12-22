import { Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState, type FormEvent } from 'react';

import ConfirmDeleteButton from '@/components/ConfirmDeleteButton';
import DashboardLayout from '@/layouts/DashboardLayout';
import type { WorkoutFilters, WorkoutIndexPageProps } from '@/types';

import { labelFor, workoutDifficultyStyles } from './vocabulary';

export default function WorkoutsIndex({ appName, user, can, workouts, filters, vocabulary }: WorkoutIndexPageProps) {
    const [search, setSearch] = useState(filters.search);
    const [difficulty, setDifficulty] = useState(filters.difficulty);
    const [category, setCategory] = useState(filters.category);

    // The filters this page last asked the server for, so a response can be told
    // apart from filters that arrive from outside (pagination, back/forward).
    const requested = useRef(filters);

    useEffect(() => {
        const current = requested.current;
        if (
            filters.search === current.search &&
            filters.difficulty === current.difficulty &&
            filters.category === current.category
        ) {
            return;
        }

        requested.current = filters;
        setSearch(filters.search);
        setDifficulty(filters.difficulty);
        setCategory(filters.category);
    }, [filters]);

    const changed = (next: WorkoutFilters) =>
        next.search !== requested.current.search ||
        next.difficulty !== requested.current.difficulty ||
        next.category !== requested.current.category;

    const apply = (next: WorkoutFilters) => {
        requested.current = next;

        const params: Record<string, string> = {};
        for (const [key, value] of Object.entries(next)) {
            if (value !== '') {
                params[key] = value;
            }
        }

        router.get('/dashboard/workouts', params, { preserveState: true, preserveScroll: true });
    };

    // Query as the filters change: immediately for the selects, and once typing
    // settles for the search box.
    useEffect(() => {
        const next = { search, difficulty, category };
        if (!changed(next)) {
            return;
        }

        const timer = setTimeout(() => apply(next), 300);
        return () => clearTimeout(timer);
    }, [search, difficulty, category]);

    const changeDifficulty = (value: string) => {
        setDifficulty(value);
        apply({ search, difficulty: value, category });
    };

    const changeCategory = (value: string) => {
        setCategory(value);
        apply({ search, difficulty, category: value });
    };

    const submit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();

        const next = { search, difficulty, category };
        if (changed(next)) {
            apply(next);
        }
    };

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6 flex items-center justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Workouts</h1>
                    <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                        The ordered routines every athlete follows.
                    </p>
                </div>
                {can['workouts.create'] && (
                    <Link
                        href="/dashboard/workouts/create"
                        className="rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-red-500"
                    >
                        Add workout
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

                <div className="flex flex-col gap-1">
                    <label htmlFor="category" className="text-sm font-medium">
                        Category
                    </label>
                    <select
                        id="category"
                        value={category}
                        onChange={(event) => changeCategory(event.target.value)}
                        className="w-48 rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                    >
                        <option value="">All categories</option>
                        {vocabulary.categories.map((option) => (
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
                            <th className="px-6 py-3 font-medium">Difficulty</th>
                            <th className="px-6 py-3 font-medium">Category</th>
                            <th className="px-6 py-3 font-medium">Duration</th>
                            <th className="px-6 py-3 font-medium">Exercises</th>
                            <th className="px-6 py-3 text-right font-medium">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {workouts.data.map((workout) => (
                            <tr
                                key={workout.id}
                                className="border-b border-gray-100 last:border-0 dark:border-neutral-800"
                            >
                                <td className="px-6 py-3 font-medium">
                                    <Link
                                        href={`/dashboard/workouts/${workout.id}`}
                                        className="transition hover:text-red-600 hover:underline"
                                    >
                                        {workout.name}
                                    </Link>
                                </td>
                                <td className="px-6 py-3">
                                    <span
                                        className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${workoutDifficultyStyles[workout.difficulty]}`}
                                    >
                                        {labelFor(vocabulary.difficulties, workout.difficulty)}
                                    </span>
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">
                                    {workout.category ? labelFor(vocabulary.categories, workout.category) : '—'}
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">
                                    {workout.estimated_duration === null ? '—' : `${workout.estimated_duration} min`}
                                </td>
                                <td className="px-6 py-3 text-gray-600 dark:text-neutral-400">
                                    {workout.exercises_count ?? 0}
                                </td>
                                <td className="px-6 py-3">
                                    <div className="flex justify-end gap-2">
                                        {can['workouts.update'] && (
                                            <Link
                                                href={`/dashboard/workouts/${workout.id}/edit`}
                                                className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                            >
                                                Edit
                                            </Link>
                                        )}
                                        {can['workouts.delete'] && (
                                            <ConfirmDeleteButton
                                                url={`/dashboard/workouts/${workout.id}`}
                                                message={`Delete workout "${workout.name}"?`}
                                            />
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {workouts.data.length === 0 && (
                            <tr>
                                <td colSpan={6} className="px-6 py-8 text-center text-gray-500 dark:text-neutral-400">
                                    No workouts match these filters.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>

            {workouts.last_page > 1 && (
                <nav className="mt-4 flex items-center gap-1" aria-label="Pagination">
                    {workouts.links.map((link, index) =>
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
