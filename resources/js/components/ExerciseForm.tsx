import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import type { EquipmentSummary, ExerciseSummary, ExerciseVocabulary } from '@/types';

interface Props {
    exercise?: ExerciseSummary;
    vocabulary: ExerciseVocabulary;
    equipment: EquipmentSummary[];
}

interface FormData {
    name: string;
    description: string;
    exercise_type: string;
    category: string;
    difficulty: string;
    track_options: string[];
    primary_muscle: string;
    secondary_muscles: string[];
    equipment_ids: number[];
}

const fieldClass =
    'w-full max-w-md rounded-lg border border-gray-300 bg-white px-3.5 py-2.5 text-sm outline-none transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20 dark:border-neutral-700 dark:bg-neutral-950';

const choiceClass =
    'flex cursor-pointer items-center gap-2 rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm transition hover:bg-gray-50 dark:border-neutral-700 dark:bg-neutral-900 dark:hover:bg-neutral-800';

function FieldError({ message }: { message?: string }) {
    if (!message) return null;

    return (
        <p role="alert" className="text-sm text-red-600 dark:text-red-400">
            {message}
        </p>
    );
}

export default function ExerciseForm({ exercise, vocabulary, equipment }: Props) {
    const { data, setData, post, put, processing, errors } = useForm<FormData>({
        name: exercise?.name ?? '',
        description: exercise?.description ?? '',
        exercise_type: exercise?.exercise_type ?? '',
        category: exercise?.category ?? '',
        difficulty: exercise?.difficulty ?? '',
        track_options: exercise?.track_options ?? [],
        primary_muscle: exercise?.primary_muscle ?? '',
        secondary_muscles: exercise?.secondary_muscles ?? [],
        equipment_ids: exercise?.equipment.map((item) => item.id) ?? [],
    });

    const submit = (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (exercise) {
            put(`/dashboard/exercises/${exercise.id}`);
        } else {
            post('/dashboard/exercises');
        }
    };

    const toggleChoice = (field: 'track_options' | 'secondary_muscles', value: string) => {
        const current = data[field];
        setData(field, current.includes(value) ? current.filter((item) => item !== value) : [...current, value]);
    };

    const toggleEquipment = (id: number) => {
        setData(
            'equipment_ids',
            data.equipment_ids.includes(id)
                ? data.equipment_ids.filter((item) => item !== id)
                : [...data.equipment_ids, id],
        );
    };

    const allErrors = errors as Record<string, string | undefined>;
    const itemError = (field: string, index: number) => allErrors[`${field}.${index}`];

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

            <div className="grid gap-6 sm:grid-cols-2">
                <div className="flex flex-col gap-2">
                    <label htmlFor="exercise_type" className="text-sm font-medium">
                        Exercise type
                    </label>
                    <select
                        id="exercise_type"
                        value={data.exercise_type}
                        onChange={(event) => setData('exercise_type', event.target.value)}
                        required
                        className={fieldClass}
                        aria-invalid={Boolean(errors.exercise_type)}
                    >
                        <option value="" disabled>
                            Select a type
                        </option>
                        {vocabulary.exercise_types.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                    <FieldError message={errors.exercise_type} />
                </div>

                <div className="flex flex-col gap-2">
                    <label htmlFor="category" className="text-sm font-medium">
                        Category
                    </label>
                    <select
                        id="category"
                        value={data.category}
                        onChange={(event) => setData('category', event.target.value)}
                        required
                        className={fieldClass}
                        aria-invalid={Boolean(errors.category)}
                    >
                        <option value="" disabled>
                            Select a category
                        </option>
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
                    <label htmlFor="primary_muscle" className="text-sm font-medium">
                        Primary muscle
                    </label>
                    <select
                        id="primary_muscle"
                        value={data.primary_muscle}
                        onChange={(event) => setData('primary_muscle', event.target.value)}
                        required
                        className={fieldClass}
                        aria-invalid={Boolean(errors.primary_muscle)}
                    >
                        <option value="" disabled>
                            Select a muscle
                        </option>
                        {vocabulary.muscles.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                    <FieldError message={errors.primary_muscle} />
                </div>
            </div>

            <div className="flex flex-col gap-2">
                <span className="text-sm font-medium">Tracking options</span>
                <p className="text-xs text-gray-500 dark:text-neutral-400">
                    Choose 1 to 3 options, each one different.
                </p>
                <div className="grid gap-2 sm:grid-cols-3">
                    {vocabulary.track_options.map((option) => (
                        <label key={option.value} className={choiceClass}>
                            <input
                                type="checkbox"
                                name="track_options[]"
                                value={option.value}
                                checked={data.track_options.includes(option.value)}
                                onChange={() => toggleChoice('track_options', option.value)}
                                className="h-4 w-4 rounded border-gray-300 text-red-600 focus:ring-red-500 dark:border-neutral-700 dark:bg-neutral-950"
                            />
                            <span>{option.label}</span>
                        </label>
                    ))}
                </div>
                <FieldError message={errors.track_options} />
                {data.track_options.map((value, index) => (
                    <FieldError key={value} message={itemError('track_options', index)} />
                ))}
            </div>

            <div className="flex flex-col gap-2">
                <span className="text-sm font-medium">Secondary muscles</span>
                <p className="text-xs text-gray-500 dark:text-neutral-400">
                    Optional, up to 16 muscles, each one different.
                </p>
                <div className="grid gap-2 sm:grid-cols-3 lg:grid-cols-4">
                    {vocabulary.muscles.map((option) => (
                        <label key={option.value} className={choiceClass}>
                            <input
                                type="checkbox"
                                name="secondary_muscles[]"
                                value={option.value}
                                checked={data.secondary_muscles.includes(option.value)}
                                onChange={() => toggleChoice('secondary_muscles', option.value)}
                                className="h-4 w-4 rounded border-gray-300 text-red-600 focus:ring-red-500 dark:border-neutral-700 dark:bg-neutral-950"
                            />
                            <span>{option.label}</span>
                        </label>
                    ))}
                </div>
                <FieldError message={errors.secondary_muscles} />
                {data.secondary_muscles.map((value, index) => (
                    <FieldError key={value} message={itemError('secondary_muscles', index)} />
                ))}
            </div>

            <div className="flex flex-col gap-2">
                <span className="text-sm font-medium">Equipment</span>
                <p className="text-xs text-gray-500 dark:text-neutral-400">Equipment this exercise uses.</p>
                <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                    {equipment.map((item) => (
                        <label key={item.id} className={choiceClass}>
                            <input
                                type="checkbox"
                                name="equipment_ids[]"
                                value={item.id}
                                checked={data.equipment_ids.includes(item.id)}
                                onChange={() => toggleEquipment(item.id)}
                                className="h-4 w-4 rounded border-gray-300 text-red-600 focus:ring-red-500 dark:border-neutral-700 dark:bg-neutral-950"
                            />
                            <span>{item.name}</span>
                        </label>
                    ))}
                </div>
                <FieldError message={errors.equipment_ids} />
                {data.equipment_ids.map((id, index) => (
                    <FieldError key={id} message={itemError('equipment_ids', index)} />
                ))}
            </div>

            <button
                type="submit"
                disabled={processing}
                className="flex w-full max-w-md items-center justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-red-500 disabled:cursor-not-allowed disabled:opacity-60"
            >
                {processing ? 'Saving...' : exercise ? 'Save exercise' : 'Add exercise'}
            </button>
        </form>
    );
}
