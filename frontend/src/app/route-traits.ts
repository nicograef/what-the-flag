/** What a route's `handle` declares about its chrome: a run fills the screen, home and share show the footer. */
export interface RouteTraits {
  playing?: true;
  footer?: true;
}

/** Whether any matched route's `handle` sets `trait`. */
export function hasTrait(
  handles: unknown[],
  trait: keyof RouteTraits,
): boolean {
  return handles.some(
    (handle) =>
      typeof handle === "object" &&
      handle !== null &&
      (handle as RouteTraits)[trait] === true,
  );
}
