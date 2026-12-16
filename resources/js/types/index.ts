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
