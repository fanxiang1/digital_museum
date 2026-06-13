export type OrderedMaterial = { id: string; displayOrder: number };

export function reorderMaterials(items: OrderedMaterial[], from: number, to: number): OrderedMaterial[] {
  const next = [...items];
  const [moved] = next.splice(from, 1);
  next.splice(to, 0, moved);
  return next.map((item, index) => ({ ...item, displayOrder: index }));
}
