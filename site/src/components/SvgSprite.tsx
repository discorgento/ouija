// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

export function SvgSprite() {
  return (
    <svg width="0" height="0" style={{ position: 'absolute' }} aria-hidden="true">
      <defs>
        <symbol id="i-split" viewBox="0 0 24 24">
          <rect x="3" y="4" width="18" height="16" rx="2" />
          <path d="M12 4v16" />
        </symbol>
        <symbol id="i-folder" viewBox="0 0 24 24">
          <path d="M4 20h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.7-.9l-.8-1.2A2 2 0 0 0 7.9 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2z" />
        </symbol>
        <symbol id="i-bell" viewBox="0 0 24 24">
          <path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
          <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
        </symbol>
        <symbol id="i-pin" viewBox="0 0 24 24">
          <path d="M12 17v5" />
          <path d="M5 17h14v-1.8a2 2 0 0 0-1.1-1.8l-1.9-1V6h1a2 2 0 0 0 0-4H8a2 2 0 0 0 0 4h1v6.4l-1.9 1A2 2 0 0 0 6 15.2V17z" />
        </symbol>
        <symbol id="i-restore" viewBox="0 0 24 24">
          <path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" />
          <path d="M3 3v5h5" />
        </symbol>
        <symbol id="i-search" viewBox="0 0 24 24">
          <circle cx="11" cy="11" r="7.5" />
          <path d="m21 21-4.3-4.3" />
        </symbol>
        <symbol id="i-mouse" viewBox="0 0 24 24">
          <path d="M3 3l7.07 16.97 2.51-7.39 7.39-2.51L3 3z" />
          <path d="m13 13 6 6" />
        </symbol>
        <symbol id="i-download" viewBox="0 0 24 24">
          <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
          <path d="m7 10 5 5 5-5" />
          <path d="M12 15V3" />
        </symbol>
        <symbol id="i-terminal" viewBox="0 0 24 24">
          <path d="m4 17 6-6-6-6" />
          <path d="M12 19h8" />
        </symbol>
        <symbol id="i-shield" viewBox="0 0 24 24">
          <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
        </symbol>
        <symbol id="i-alert" viewBox="0 0 24 24">
          <path d="M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z" />
          <path d="M12 9v4M12 17h.01" />
        </symbol>
        <symbol id="i-chat" viewBox="0 0 24 24">
          <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
        </symbol>
        <symbol id="i-cpu" viewBox="0 0 24 24">
          <rect x="5" y="5" width="14" height="14" rx="2" />
          <path d="M9 9h6v6H9zM9 1v4M15 1v4M9 19v4M15 19v4M1 9h4M1 15h4M19 9h4M19 15h4" />
        </symbol>
        <symbol id="i-code" viewBox="0 0 24 24">
          <path d="m16 18 6-6-6-6" />
          <path d="m8 6-6 6 6 6" />
        </symbol>
        <symbol id="i-book" viewBox="0 0 24 24">
          <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
          <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z" />
        </symbol>
        <symbol id="i-plug" viewBox="0 0 24 24">
          <path d="M12 22v-5" />
          <path d="M9 8V2M15 8V2" />
          <path d="M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8z" />
        </symbol>
        <symbol id="i-menu" viewBox="0 0 24 24">
          <path d="M4 6h16M4 12h16M4 18h16" />
        </symbol>
        <symbol id="i-close" viewBox="0 0 24 24">
          <path d="M18 6 6 18M6 6l12 12" />
        </symbol>
        <symbol id="i-chevron" viewBox="0 0 24 24">
          <path d="m9 6 6 6-6 6" />
        </symbol>
        <symbol id="i-copy" viewBox="0 0 24 24">
          <rect x="9" y="9" width="13" height="13" rx="2" />
          <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
        </symbol>
        <symbol id="i-check" viewBox="0 0 24 24">
          <path d="M20 6 9 17l-5-5" />
        </symbol>
        <symbol id="i-external" viewBox="0 0 24 24">
          <path d="M15 3h6v6M10 14 21 3M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" />
        </symbol>
        <symbol id="i-info" viewBox="0 0 24 24">
          <circle cx="12" cy="12" r="10" />
          <path d="M12 16v-4M12 8h.01" />
        </symbol>
        <symbol id="i-arrow-left" viewBox="0 0 24 24">
          <path d="m12 19-7-7 7-7M19 12H5" />
        </symbol>
        <symbol id="i-arrow-right" viewBox="0 0 24 24">
          <path d="m12 5 7 7-7 7M5 12h14" />
        </symbol>
        <symbol id="i-hash" viewBox="0 0 24 24">
          <path d="M4 9h16M4 15h16M10 3 8 21M16 3l-2 18" />
        </symbol>
        <symbol id="i-layers" viewBox="0 0 24 24">
          <path d="m12 2 10 5.5-10 5.5L2 7.5 12 2z" />
          <path d="m2 12.5 10 5.5 10-5.5" />
          <path d="m2 17.5 10 5.5 10-5.5" />
        </symbol>
        <symbol id="i-keyboard" viewBox="0 0 24 24">
          <rect x="2" y="4" width="20" height="16" rx="2" />
          <path d="M6 8h.01M10 8h.01M14 8h.01M18 8h.01M8 12h.01M12 12h.01M16 12h.01M7 16h10" />
        </symbol>
        <symbol id="i-agents" viewBox="0 0 24 24">
          <circle cx="9" cy="8" r="3.2" />
          <path d="M2.5 20a6.5 6.5 0 0 1 13 0" />
          <circle cx="17" cy="9" r="2.5" />
          <path d="M15.5 14.6A5.5 5.5 0 0 1 21.5 20" />
        </symbol>
        <symbol id="i-inbox" viewBox="0 0 24 24">
          <path d="M4 4h16l2 9v5a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2v-5l2-9z" />
          <path d="M2 13h5l2 3h6l2-3h5" />
        </symbol>
        <symbol id="i-clock" viewBox="0 0 24 24">
          <circle cx="12" cy="12" r="9" />
          <path d="M12 7v5l3 2" />
        </symbol>
        <symbol id="i-history" viewBox="0 0 24 24">
          <path d="M3 12a9 9 0 1 0 3-6.7L3 8" />
          <path d="M3 3v5h5" />
          <path d="M12 8v4l3 2" />
        </symbol>
        <symbol id="i-moon" viewBox="0 0 24 24">
          <path d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5z" />
        </symbol>
        <symbol id="i-note" viewBox="0 0 24 24">
          <path d="M5 3h11l4 4v14a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1z" />
          <path d="M15 3v5h5" />
          <path d="M8 13h8M8 17h6" />
        </symbol>
        <symbol id="i-file" viewBox="0 0 24 24">
          <path d="M6 2h8l5 5v15H6V2z" />
          <path d="M14 2v6h5" />
          <path d="M9 13h7M9 17h5" />
        </symbol>
        <symbol id="i-git" viewBox="0 0 24 24">
          <circle cx="6" cy="18" r="2.5" />
          <circle cx="6" cy="6" r="2.5" />
          <circle cx="18" cy="6" r="2.5" />
          <path d="M6 8.5v7M18 8.5v.5a4 4 0 0 1-4 4H8" />
        </symbol>
        <symbol id="i-plugins" viewBox="0 0 24 24">
          <rect x="3" y="3" width="7" height="7" rx="1.5" />
          <rect x="14" y="3" width="7" height="7" rx="1.5" />
          <rect x="3" y="14" width="7" height="7" rx="1.5" />
          <path d="M17.5 14v7M14 17.5h7" />
        </symbol>
        <symbol id="i-container" viewBox="0 0 24 24">
          <path d="M4 7.5 12 3l8 4.5v9L12 21l-8-4.5z" />
          <path d="M4 7.5 12 12l8-4.5M12 12v9" />
        </symbol>
        <symbol id="i-arrows" viewBox="0 0 24 24">
          <path d="m8 7-4 5 4 5M16 7l4 5-4 5M4 12h16" />
        </symbol>
        <symbol id="i-volume" viewBox="0 0 24 24">
          <path d="M11 5 6 9H3v6h3l5 4V5z" />
          <path d="M15.5 8.5a5 5 0 0 1 0 7M18.5 5.5a9 9 0 0 1 0 13" />
        </symbol>
        <symbol id="i-globe" viewBox="0 0 24 24">
          <circle cx="12" cy="12" r="9.5" />
          <ellipse cx="12" cy="12" rx="4.2" ry="9.5" />
          <path d="M2.8 9.2h18.4M2.8 14.8h18.4" />
        </symbol>
      </defs>
    </svg>
  );
}
