// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

/** The buttons' symbols, drawn after the Nerd Font ones the real ouija shows in Ghostty. */
const PATHS = {
  pin: 'M5 2h6M6 2v5L4 9.5h8L10 7V2M8 9.5V14',
  close: 'M4 4l8 8M12 4l-8 8',
  plus: 'M8 3v10M3 8h10',
  find: 'M7 2.5a4.5 4.5 0 1 0 0 9 4.5 4.5 0 0 0 0-9ZM10.5 10.5 14 14',
  branch: 'M5 2v12M5 11c0-3.5 6-2 6-6V3',
  moon: 'M12.8 10.2A5.6 5.6 0 0 1 6.2 2.6a5.6 5.6 0 1 0 6.6 7.600Z',
  folder: 'M1 3h5l1.500 1.500H13V6H4L1 11.500ZM4.700 7H15.500L13 13H1.700Z',
  split: 'M2.500 3h11v10h-11zM8 3v10',
  sound: 'M2 6h2.500L8 3v10l-3.500-3H2ZM10.500 5.500a3.500 3.500 0 0 1 0 5M12.500 3.500a6.500 6.500 0 0 1 0 9',
  mute: 'M2 6h2.500L8 3v10l-3.500-3H2ZM10.500 6l4 4M14.500 6l-4 4',
  hide: 'M8 4 4 8l4 4M13 4 9 8l4 4',
  reopen: 'M3 6h6.500a3.500 3.500 0 0 1 0 7H6M3 6l3-3M3 6l3 3',
  gear: 'M12.78 6.52L14.78 6.70L14.78 9.30L12.78 9.48L12.42 10.33L13.71 11.87L11.87 13.71L10.33 12.42L9.48 12.78L9.30 14.78L6.70 14.78L6.52 12.78L5.67 12.42L4.13 13.71L2.29 11.87L3.58 10.33L3.22 9.48L1.22 9.30L1.22 6.70L3.22 6.52L3.58 5.67L2.29 4.13L4.13 2.29L5.67 3.58L6.52 3.22L6.70 1.22L9.30 1.22L9.48 3.22L10.33 3.58L11.87 2.29L13.71 4.13L12.42 5.67ZM8 5.700a2.300 2.300 0 1 0 0 4.600 2.300 2.300 0 0 0 0-4.600Z',
  box: 'M8 1.200 14 4.200 8 7.200 2 4.200ZM1.400 5.500 7.400 8.500v6.400l-6-3ZM14.600 5.500l-6 3v6.400l6-3Z',
  book: 'M4.500 1H14v10.500h-1V14h1v1H4.500A2.500 2.500 0 0 1 2 12.500v-9A2.500 2.500 0 0 1 4.500 1ZM5.500 4v1H11.500V4ZM5.500 6.500v1H11.500v-1ZM4.500 11.500a1.250 1.250 0 0 0 0 2.500H11.800v-2.500Z',
  doc: 'M3 1h6v4.500h4V15H3ZM10 1l3 3.500h-3Z',
  git: 'M4.500 5.500v5M4.500 10.500c0-3 7-1.500 7-4.500M4.500 2a1.750 1.750 0 1 0 0 3.500 1.750 1.750 0 0 0 0-3.500ZM4.500 10.500a1.750 1.750 0 1 0 0 3.500 1.750 1.750 0 0 0 0-3.500ZM11.500 2.500a1.750 1.750 0 1 0 0 3.500 1.750 1.750 0 0 0 0-3.500Z',
  heart: 'M8 13.500S2 9.800 2 5.900A3 3 0 0 1 8 4.600a3 3 0 0 1 6 1.300c0 3.900-6 7.600-6 7.600Z',
} as const;

export type IconName = keyof typeof PATHS;

/** Those the font draws filled. */
const SOLID: ReadonlySet<IconName> = new Set(['pin', 'heart']);
const FLAT: ReadonlySet<IconName> = new Set(['gear', 'folder', 'box', 'book', 'doc']);

export function Icon({ name }: { name: IconName }) {
  return (
    <svg className={`tic${SOLID.has(name) ? ' solid' : FLAT.has(name) ? ' flat' : ''}`} viewBox="0 0 16 16" aria-hidden="true">
      <path d={PATHS[name]} />
    </svg>
  );
}

/** Ghostty's header bar, as GNOME draws it. */
export function GhosttyBar() {
  return (
    <div className="gbar">
      <span className="gl">
        <svg className="tic" viewBox="0 0 16 16">
          <path d="M3 2.500h10a.5.5 0 0 1 .5.5v10a.5.5 0 0 1-.5.5H3a.5.5 0 0 1-.5-.5V3a.5.5 0 0 1 .5-.5ZM8 5v6M5 8h6" />
        </svg>
        <i />
        <svg className="tic" viewBox="0 0 16 16">
          <path d="m4 6.500 4 4 4-4" />
        </svg>
      </span>
      <b>ghostty</b>
      <span className="gr">
        <svg className="tic" viewBox="0 0 16 16">
          <path d="M2.500 2.500h4v4h-4zM9.500 2.500h4v4h-4zM2.500 9.500h4v4h-4zM9.500 9.500h4v4h-4z" />
        </svg>
        <svg className="tic" viewBox="0 0 16 16">
          <path d="M2.500 4h11M2.500 8h11M2.500 12h11" />
        </svg>
        <em>
          <svg className="tic" viewBox="0 0 16 16">
            <path d="M4 11h8" />
          </svg>
        </em>
        <em>
          <svg className="tic" viewBox="0 0 16 16">
            <path d="M4.500 4.500h7v7h-7z" />
          </svg>
        </em>
        <em>
          <Icon name="close" />
        </em>
      </span>
    </div>
  );
}
