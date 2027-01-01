import { computed, shallowRef, type Ref } from "vue";

export function useRowSelection<T, ID extends string | number>(rows: Ref<T[]>, idOf: (row: T) => ID) {
  const selected = shallowRef<ID[]>([]);
  const selectedSet = computed(() => new Set(selected.value));
  const chosen = computed(() => rows.value.filter(row => selectedSet.value.has(idOf(row))));
  const allChecked = computed(() => rows.value.length > 0 && chosen.value.length === rows.value.length);

  function toggle(row: T) {
    const id = idOf(row);
    selected.value = selectedSet.value.has(id)
      ? selected.value.filter(value => value !== id)
      : [...selected.value, id];
  }

  function toggleAll() {
    selected.value = allChecked.value ? [] : rows.value.map(idOf);
  }

  return { selected, selectedSet, chosen, allChecked, toggle, toggleAll };
}
