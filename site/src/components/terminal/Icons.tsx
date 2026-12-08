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
  folder: 'M2 4h4l1.500 1.500H14V12.500H2Z',
  split: 'M2.500 3h11v10h-11zM8 3v10',
  sound: 'M2 6h2.500L8 3v10l-3.500-3H2ZM10.500 5.500a3.500 3.500 0 0 1 0 5M12.500 3.500a6.500 6.500 0 0 1 0 9',
  mute: 'M2 6h2.500L8 3v10l-3.500-3H2ZM10.500 6l4 4M14.500 6l-4 4',
  hide: 'M8 4 4 8l4 4M13 4 9 8l4 4',
  reopen: 'M3 6h6.500a3.500 3.500 0 0 1 0 7H6M3 6l3-3M3 6l3 3',
} as const;

export function Icon({ name }: { name: keyof typeof PATHS }) {
  return (
    <svg className="tic" viewBox="0 0 16 16" aria-hidden="true">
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
