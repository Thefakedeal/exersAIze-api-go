import type { EquipmentCategory } from '@/types';

export const equipmentCategoryLabels: Record<EquipmentCategory, string> = {
    free_weights: 'Free weights',
    machines: 'Machines',
    accessories: 'Accessories',
};

export const equipmentCategoryOptions = (Object.keys(equipmentCategoryLabels) as EquipmentCategory[]).map((value) => ({
    value,
    label: equipmentCategoryLabels[value],
}));
