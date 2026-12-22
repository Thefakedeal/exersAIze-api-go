import WorkoutForm from '@/components/WorkoutForm';
import DashboardLayout from '@/layouts/DashboardLayout';
import type { WorkoutFormPageProps } from '@/types';

export default function WorkoutsEdit({
    appName,
    user,
    can,
    vocabulary,
    exercise_options,
    workout,
}: WorkoutFormPageProps) {
    if (!workout) {
        return null;
    }

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Edit workout</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Workout names must stay unique across the catalog.
                </p>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <WorkoutForm workout={workout} vocabulary={vocabulary} exerciseOptions={exercise_options} />
            </div>
        </DashboardLayout>
    );
}
