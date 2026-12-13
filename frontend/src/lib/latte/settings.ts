import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { getSettings, saveFields, saveOptions, type Field, type Options, type Settings } from ".";

const key = ["settings"];

export const useSettings = () => useQuery({ queryKey: key, queryFn: getSettings });

export function useReloadSettings() {
  const client = useQueryClient();
  return () => client.invalidateQueries({ queryKey: key });
}

export function useSaveFields() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: saveFields,
    onMutate: async (fields: Field[]) => {
      await client.cancelQueries({ queryKey: key });
      const before = client.getQueryData<Settings>(key);
      if (before) client.setQueryData<Settings>(key, { ...before, fields });
      return before;
    },
    onError: (_err, _fields, before) => {
      if (before) client.setQueryData(key, before);
    },
  });
}

export function useSaveOptions() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: saveOptions,
    onMutate: async (options: Options) => {
      await client.cancelQueries({ queryKey: key });
      const before = client.getQueryData<Settings>(key);
      if (before) client.setQueryData<Settings>(key, { ...before, options });
      return before;
    },
    onError: (_err, _options, before) => {
      if (before) client.setQueryData(key, before);
    },
  });
}
