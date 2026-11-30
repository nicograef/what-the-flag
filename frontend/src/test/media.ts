/** The media features the fake `matchMedia` answers; anything else does not match. */
interface Media {
  standalone: boolean;
}

const defaults: Media = { standalone: false };
let media: Media = { ...defaults };

function matches(query: string): boolean {
  if (query.includes("display-mode: standalone")) return media.standalone;
  return false;
}

/** Switches the faked media features; set it before rendering. */
export function setMedia(next: Partial<Media>): void {
  media = { ...media, ...next };
}

export function resetMedia(): void {
  media = { ...defaults };
}

/** A query list fixed at its answer; nothing ever fires its change event. */
class FakeMediaQueryList extends EventTarget implements MediaQueryList {
  readonly media: string;
  readonly matches: boolean;
  onchange = null;

  constructor(query: string) {
    super();
    this.media = query;
    this.matches = matches(query);
  }

  addListener(): void {}

  removeListener(): void {}
}

/** jsdom has no `matchMedia`; this one reads the features `setMedia` sets. */
export function installMatchMedia(): void {
  window.matchMedia = (query: string): MediaQueryList =>
    new FakeMediaQueryList(query);
}
