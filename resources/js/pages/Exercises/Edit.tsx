import ExerciseForm from '@/components/ExerciseForm';
import DashboardLayout from '@/layouts/DashboardLayout';
import type { ExerciseFormPageProps } from '@/types';

export default function ExercisesEdit({ appName, user, can, vocabulary, equipment, exercise }: ExerciseFormPageProps) {
    if (!exercise) {
        return null;
    }

    return (
        <DashboardLayout appName={appName} user={user} can={can}>
            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Edit exercise</h1>
                <p className="mt-1 text-sm text-gray-600 dark:text-neutral-400">
                    Exercise names must stay unique across the catalog.
                </p>
            </div>

            <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-neutral-800 dark:bg-neutral-900">
                <ExerciseForm exercise={exercise} vocabulary={vocabulary} equipment={equipment} />
            </div>
        </DashboardLayout>
    );
}
