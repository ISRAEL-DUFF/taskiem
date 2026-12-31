// What the signed-in operator's roles let them do (GET /v1/ops/me). The
// server decides on every request; this only keeps the screen from offering
// what it would refuse.

import { createContext, useContext } from "react";

export const CanContext = createContext<readonly string[]>([]);

/** Whether they are an Owner with nobody to approve what they ask for. */
export const AloneContext = createContext(false);

export const useAlone = (): boolean => useContext(AloneContext);

export function useCan(): (permission: string) => boolean {
  const can = useContext(CanContext);
  return (p) => can.includes(p);
}
