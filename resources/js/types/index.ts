export interface SharedPageProps {
    appName: string;
    user: {
        name: string;
        email: string;
    };
    can: Record<string, boolean>;
}

export interface PermissionOption {
    id: number;
    name: string;
}

export interface RoleOption {
    id: number;
    name: string;
}

export interface RoleSummary {
    id: number;
    name: string;
    locked: boolean;
}

export interface UserSummary {
    id: number;
    name: string;
    email: string;
    role_names: string[];
    current: boolean;
    super_admin: boolean;
    locked_roles: boolean;
}

export type EquipmentCategory = 'free_weights' | 'machines' | 'accessories';

export interface EquipmentSummary {
    id: number;
    name: string;
    category: EquipmentCategory;
    description: string | null;
    updated_at: string;
}

export interface EquipmentPageProps extends SharedPageProps {
    equipment: EquipmentSummary[];
}

export type ExerciseType = 'bodyweight' | 'weighted' | 'assisted';

export type ExerciseCategory = 'cardio' | 'stretching' | 'strength';

export type ExerciseTrackOption = 'reps' | 'time' | 'distance';

export type Muscle =
    | 'chest'
    | 'back'
    | 'traps'
    | 'shoulders'
    | 'biceps'
    | 'triceps'
    | 'forearms'
    | 'abs'
    | 'obliques'
    | 'lower_back'
    | 'glutes'
    | 'quads'
    | 'hamstrings'
    | 'calves'
    | 'adductors'
    | 'abductors';

export type Difficulty = 'easy' | 'medium' | 'hard';

export interface ExerciseSummary {
    id: string;
    name: string;
    description: string | null;
    exercise_type: ExerciseType;
    category: ExerciseCategory;
    difficulty: Difficulty;
    track_options: ExerciseTrackOption[];
    primary_muscle: Muscle;
    secondary_muscles: Muscle[] | null;
    equipment: EquipmentSummary[];
    created_at: string;
    updated_at: string;
}

export interface ExerciseEquipment {
    id: number;
    name: string;
}

export interface ExerciseDetail {
    uuid: string;
    is_custom: boolean;
    name: string;
    description: string | null;
    exercise_type: ExerciseType;
    category: ExerciseCategory;
    difficulty: Difficulty;
    track_options: ExerciseTrackOption[];
    primary_muscle: Muscle;
    secondary_muscles: Muscle[];
    equipment: ExerciseEquipment[];
    created_at: string;
    updated_at: string;
}

export interface VocabularyOption {
    value: string;
    label: string;
}

export interface ExerciseVocabulary {
    exercise_types: VocabularyOption[];
    categories: VocabularyOption[];
    difficulties: VocabularyOption[];
    track_options: VocabularyOption[];
    muscles: VocabularyOption[];
}

export interface ExerciseFilters {
    search: string;
    type: string;
    difficulty: string;
}

export interface PaginatorLink {
    url: string | null;
    label: string;
    page?: number | null;
    active: boolean;
}

export interface ExercisePaginator {
    data: ExerciseSummary[];
    links: PaginatorLink[];
    current_page: number;
    last_page: number;
    total: number;
    per_page: number;
}

export interface ExerciseVocabularyProps extends SharedPageProps {
    vocabulary: ExerciseVocabulary;
}

export interface ExerciseIndexPageProps extends ExerciseVocabularyProps {
    exercises: ExercisePaginator;
    filters: ExerciseFilters;
}

export interface ExerciseFormPageProps extends ExerciseVocabularyProps {
    equipment: EquipmentSummary[];
    exercise?: ExerciseSummary;
}

export interface ExerciseShowPageProps extends ExerciseVocabularyProps {
    exercise: ExerciseDetail;
}
