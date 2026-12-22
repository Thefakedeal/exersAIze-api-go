import type { VocabularyOption, WorkoutDifficulty } from '@/types';

export function labelFor(options: VocabularyOption[], value: string): string {
    return options.find((option) => option.value === value)?.label ?? value;
}

export const workoutDifficultyStyles: Record<WorkoutDifficulty, string> = {
    beginner: 'bg-green-100 text-green-800 dark:bg-green-950 dark:text-green-300',
    intermediate: 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300',
    advanced: 'bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-300',
};
