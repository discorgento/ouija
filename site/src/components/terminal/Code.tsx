// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// A line of code in the colors ouija gives it: enough for the few lines of
// TypeScript, JSON and Markdown that the demo shows.

const TOKEN =
  /(?<str>'[^']*'|"[^"]*"|`[^`]*`)|(?<key>\b(?:import|from|export|function|const|return|interface)\b)|(?<num>\b\d+\b)|(?<type>\b(?:Item|number|string|true)\b)|(?<id>[A-Za-z_]\w*)|(?<op>=>|[=+>?*-])/g;

export function Code({ text, plain }: { text: string; plain?: boolean }) {
  if (plain) return text.startsWith('#') ? <b className="k-key">{text}</b> : text;
  const out: React.ReactNode[] = [];
  let at = 0;
  for (const m of text.matchAll(TOKEN)) {
    if (m.index > at) out.push(text.slice(at, m.index));
    const kind = Object.entries(m.groups ?? {}).find(([, v]) => v !== undefined)?.[0];
    out.push(
      <span className={`k-${kind}`} key={m.index}>
        {m[0]}
      </span>,
    );
    at = m.index + m[0].length;
  }
  out.push(text.slice(at));
  return <>{out}</>;
}

/** The keys at the foot of a card. */
export function Keys({ keys }: { keys: readonly (readonly [key: string, what: string])[] }) {
  return (
    <>
      {keys.map(([k, what], i) => (
        <span key={k}>
          {i ? <i>·</i> : null}
          <b>{k}</b> {what}
        </span>
      ))}
    </>
  );
}
