import WorkoutForm from '@/components/WorkoutForm';
import DashboardLayout from '@/layouts/DashboardLayout';
import type { WorkoutFormPageProps } from '@/types';

export default function WorkoutsCreate({ appName, user, can, vocabulary, exercise_options }: WorkoutFormPageProps) {
    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Add workout</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Every workout here is system content shared by every athlete.
                </p>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <WorkoutForm vocabulary={vocabulary} exerciseOptions={exercise_options} />
            </div>
        </DashboardLayout>
    );
}
