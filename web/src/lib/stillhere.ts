/** Whether the page is still the one it was when this was made. For work done
 * after a rest that changes the address: React Router draws the next page in a
 * transition, so when a link is tapped just before the rest ends, the address
 * is already the next page's while this one is still up and its cleanup has not
 * run. Changing the address then would bring the person back. */
export function stillHere(): () => boolean {
  const at = window.location.pathname;
  return () => window.location.pathname === at;
}
