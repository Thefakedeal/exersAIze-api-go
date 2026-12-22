import { useRef, useState } from 'react';

import { labelFor } from '@/pages/Workouts/vocabulary';
import type { ExerciseOption, VocabularyOption } from '@/types';

interface Props {
    options: ExerciseOption[];
    muscles: VocabularyOption[];
    value: string[];
    onChange: (ids: string[]) => void;
    error?: string;
}

const rowClass =
    'flex items-center gap-3 rounded-lg border border-gray-200 bg-white px-4 py-3 dark:border-neutral-800 dark:bg-neutral-950';

const iconButtonClass =
    'rounded-lg border border-gray-300 px-2.5 py-1.5 text-sm transition hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-40 dark:border-neutral-700 dark:hover:bg-neutral-800';

export default function WorkoutExercisePicker({ options, muscles, value, onChange, error }: Props) {
    const [query, setQuery] = useState('');
    const dragIndex = useRef<number | null>(null);

    const picked = new Set(value);
    const needle = query.trim().toLowerCase();
    const available = options.filter((option) => {
        if (picked.has(option.id)) {
            return false;
        }
        if (!needle) {
            return true;
        }

        return (
            option.name.toLowerCase().includes(needle) ||
            labelFor(muscles, option.primary_muscle).toLowerCase().includes(needle)
        );
    });

    const add = (id: string) => onChange([...value, id]);
    const remove = (id: string) => onChange(value.filter((item) => item !== id));

    const move = (from: number, to: number) => {
        if (from === to || from < 0 || to < 0 || to >= value.length) {
            return;
        }

        const next = [...value];
        const [moved] = next.splice(from, 1);
        next.splice(to, 0, moved);
        onChange(next);
    };

    const emptyMessage =
        options.length === 0
            ? 'There are no system exercises yet.'
            : picked.size === options.length
              ? 'Every exercise is already in this workout.'
              : 'No exercises match this search.';

    return (
        <div className="flex flex-col gap-6">
            <div className="flex flex-col gap-2">
                <label htmlFor="exercise-search" className="text-sm font-medium">
                    Add exercises
                </label>
                <p className="text-xs text-gray-500 dark:text-neutral-400">
                    System exercises only. Added exercises go to the end of the workout.
                </p>
                <input
                    id="exercise-search"
                    type="search"
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                    placeholder="Search by name or muscle"
                    className="w-full max-w-md rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950"
                />
                <div className="max-h-64 overflow-y-auto rounded-lg border border-gray-200 dark:border-neutral-800">
                    <ul className="flex flex-col divide-y divide-gray-100 dark:divide-neutral-800">
                        {available.map((option) => (
                            <li key={option.id} className="flex items-center gap-3 px-4 py-2.5">
                                <div className="min-w-0 flex-1">
                                    <p className="truncate text-sm font-medium">{option.name}</p>
                                    <p className="text-xs text-gray-500 dark:text-neutral-400">
                                        {labelFor(muscles, option.primary_muscle)}
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => add(option.id)}
                                    className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium transition hover:bg-gray-50 dark:border-neutral-700 dark:hover:bg-neutral-800"
                                >
                                    Add
                                </button>
                            </li>
                        ))}
                        {available.length === 0 && (
                            <li className="px-4 py-3 text-sm text-gray-500 dark:text-neutral-400">{emptyMessage}</li>
                        )}
                    </ul>
                </div>
            </div>

            <div className="flex flex-col gap-2">
                <div className="flex items-baseline justify-between gap-3">
                    <span className="text-sm font-medium">Exercises in this workout</span>
                    <span className="text-xs text-gray-500 dark:text-neutral-400">{value.length} total</span>
                </div>
                <p className="text-xs text-gray-500 dark:text-neutral-400">
                    Drag a row by its handle, or use the arrows, to set the order the workout follows.
                </p>

                <ol className="flex flex-col gap-2">
                    {value.map((id, index) => {
                        const option = options.find((item) => item.id === id);
                        if (!option) {
                            return null;
                        }

                        return (
                            <li
                                key={id}
                                draggable
                                onDragStart={(event) => {
                                    dragIndex.current = index;
                                    event.dataTransfer.effectAllowed = 'move';
                                    event.dataTransfer.setData('text/plain', id);
                                }}
                                onDragOver={(event) => {
                                    event.preventDefault();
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
                                className={rowClass}
                            >
                                <span
                                    aria-hidden
                                    className="cursor-grab select-none text-gray-400 dark:text-neutral-500"
                                >
                                    ⠿
                                </span>
                                <span className="w-6 text-center text-xs font-medium text-gray-500 dark:text-neutral-400">
                                    {index + 1}
                                </span>
                                <div className="min-w-0 flex-1">
                                    <p className="truncate text-sm font-medium">{option.name}</p>
                                    <p className="text-xs text-gray-500 dark:text-neutral-400">
                                        {labelFor(muscles, option.primary_muscle)}
                                    </p>
                                </div>

                                <div className="flex items-center gap-1">
                                    <button
                                        type="button"
                                        onClick={() => move(index, index - 1)}
                                        disabled={index === 0}
                                        aria-label={`Move ${option.name} up`}
                                        className={iconButtonClass}
                                    >
                                        ↑
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => move(index, index + 1)}
                                        disabled={index === value.length - 1}
                                        aria-label={`Move ${option.name} down`}
                                        className={iconButtonClass}
                                    >
                                        ↓
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => remove(id)}
                                        aria-label={`Remove ${option.name}`}
                                        className="ml-1 rounded-lg border border-red-300 px-3 py-1.5 text-sm font-medium text-red-600 transition hover:bg-red-50 dark:border-red-800 dark:text-red-400 dark:hover:bg-red-950"
                                    >
                                        Remove
                                    </button>
                                </div>
                            </li>
                        );
                    })}
                    {value.length === 0 && (
                        <li className="rounded-lg border border-dashed border-gray-300 px-4 py-6 text-center text-sm text-gray-500 dark:border-neutral-700 dark:text-neutral-400">
                            No exercises yet. Add some from the list above.
                        </li>
                    )}
                </ol>

                {error && (
                    <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                        {error}
                    </p>
                )}
            </div>
        </div>
    );
}
