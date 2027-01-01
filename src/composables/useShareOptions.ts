import { computed, ref } from "vue";

export const periods = [1, 7, 30, 365, 0];

export function useShareOptions(batch: boolean) {
  const period = ref(batch ? 365 : 0);
  const custom = ref(false);
  const pwd = ref("");
  const fill = ref(!batch);
  const invalid = computed(
    () => custom.value && !/^[a-zA-Z0-9]{4}$/.test(pwd.value),
  );
  const options = computed(() => ({
    period: period.value,
    ...(custom.value ? { pwd: pwd.value } : {}),
  }));
  return { period, custom, pwd, fill, invalid, options };
}
