import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import type { ExerciseOption, WorkoutSummary, WorkoutVocabulary } from '@/types';

import WorkoutExercisePicker from './WorkoutExercisePicker';

interface Props {
    workout?: WorkoutSummary;
    vocabulary: WorkoutVocabulary;
    exerciseOptions: ExerciseOption[];
}

interface FormData {
    name: string;
    description: string;
    category: string;
    difficulty: string;
    estimated_duration: string;
    notes: string;
    exercise_ids: string[];
}

const fieldClass =
    'w-full max-w-md rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950';

function FieldError({ message }: { message?: string }) {
    if (!message) return null;

    return (
        <p role="alert" className="text-sm text-red-600 dark:text-red-400">
            {message}
        </p>
    );
}

export default function WorkoutForm({ workout, vocabulary, exerciseOptions }: Props) {
    const { data, setData, post, put, processing, errors } = useForm<FormData>({
        name: workout?.name ?? '',
        description: workout?.description ?? '',
        category: workout?.category ?? '',
        difficulty: workout?.difficulty ?? '',
        estimated_duration: workout && workout.estimated_duration !== null ? String(workout.estimated_duration) : '',
        notes: workout?.notes ?? '',
        exercise_ids: workout?.exercise_ids ?? [],
    });

    const submit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (workout) {
            put(`/dashboard/workouts/${workout.id}`);
        } else {
            post('/dashboard/workouts');
        }
    };

    return (
        <form onSubmit={submit} className="flex flex-col gap-6">
            <div className="flex flex-col gap-2">
                <label htmlFor="name" className="text-sm font-medium">
                    Name
                </label>
                <input
                    id="name"
                    type="text"
                    value={data.name}
                    onChange={(event) => setData('name', event.target.value)}
                    required
                    maxLength={255}
                    className={fieldClass}
                    aria-invalid={Boolean(errors.name)}
                />
                <FieldError message={errors.name} />
            </div>

            <div className="flex flex-col gap-2">
                <label htmlFor="description" className="text-sm font-medium">
                    Description
                </label>
                <textarea
                    id="description"
                    value={data.description}
                    onChange={(event) => setData('description', event.target.value)}
                    maxLength={1000}
                    rows={3}
                    className={fieldClass}
                    aria-invalid={Boolean(errors.description)}
                />
                <FieldError message={errors.description} />
            </div>

            <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
                <div className="flex flex-col gap-2">
                    <label htmlFor="category" className="text-sm font-medium">
                        Category
                    </label>
                    <select
                        id="category"
                        value={data.category}
                        onChange={(event) => setData('category', event.target.value)}
                        className={fieldClass}
                        aria-invalid={Boolean(errors.category)}
                    >
                        <option value="">No category</option>
                        {vocabulary.categories.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                    <FieldError message={errors.category} />
                </div>

                <div className="flex flex-col gap-2">
                    <label htmlFor="difficulty" className="text-sm font-medium">
                        Difficulty
                    </label>
                    <select
                        id="difficulty"
                        value={data.difficulty}
                        onChange={(event) => setData('difficulty', event.target.value)}
                        required
                        className={fieldClass}
                        aria-invalid={Boolean(errors.difficulty)}
                    >
                        <option value="" disabled>
                            Select a difficulty
                        </option>
                        {vocabulary.difficulties.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                    <FieldError message={errors.difficulty} />
                </div>

                <div className="flex flex-col gap-2">
                    <label htmlFor="estimated_duration" className="text-sm font-medium">
                        Duration (minutes)
                    </label>
                    <input
                        id="estimated_duration"
                        type="number"
                        min={0}
                        step={1}
                        value={data.estimated_duration}
                        onChange={(event) => setData('estimated_duration', event.target.value)}
                        className={fieldClass}
                        aria-invalid={Boolean(errors.estimated_duration)}
                    />
                    <FieldError message={errors.estimated_duration} />
                </div>
            </div>

            <div className="flex flex-col gap-2">
                <label htmlFor="notes" className="text-sm font-medium">
                    Notes
                </label>
                <textarea
                    id="notes"
                    value={data.notes}
                    onChange={(event) => setData('notes', event.target.value)}
                    maxLength={5000}
                    rows={4}
                    className={fieldClass}
                    aria-invalid={Boolean(errors.notes)}
                />
                <FieldError message={errors.notes} />
            </div>

            <div className="border-t border-gray-200 pt-6 dark:border-neutral-800">
                <WorkoutExercisePicker
                    options={exerciseOptions}
                    muscles={vocabulary.muscles}
                    value={data.exercise_ids}
                    onChange={(ids) => setData('exercise_ids', ids)}
                    error={errors.exercise_ids}
                />
            </div>

            <button
                type="submit"
                disabled={processing}
                className="flex w-full max-w-md items-center justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-red-500 disabled:cursor-not-allowed disabled:opacity-60"
            >
                {processing ? 'Saving...' : workout ? 'Save workout' : 'Add workout'}
            </button>
        </form>
    );
}
