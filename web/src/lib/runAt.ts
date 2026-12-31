import { useLocation } from "react-router-dom";

/** Where a run opens (none: the list), keeping the filters of the list it is
 * read from. */
export function useRunAt() {
  const { search } = useLocation();
  return (id = "", canvas = false) => {
    const next = new URLSearchParams(search);
    next.delete("view");
    if (canvas) next.set("view", "canvas");
    return `/runs${id && `/${id}`}${next.size > 0 ? `?${next}` : ""}`;
  };
}
