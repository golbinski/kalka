// The icons of kalka's documents and what they hold, one per kind, the same
// everywhere. Always beside a word or a title, so they are decoration to a
// screen reader.
const PATHS = {
  domain: 'M12 6.5C10 5 7 4.4 3 5v13c4-.6 7 0 9 1.5 2-1.5 5-2.1 9-1.5V5c-4-.6-7 0-9 1.5zM12 6.5v13',
  blueprint: 'M6 3h8l5 5v13H6zM14 3v5h5M9 13h7M9 17h5',
  folder: 'M3 6h6l2 2.5h10V19H3z',
  seed: 'M12 21v-9M12 13c0-4-3-6-8-6 0 4 3 6 8 6zM12 11c0-4 3-6 8-6 0 4-3 6-8 6z',
  goal: 'M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0M7 12a5 5 0 1 0 10 0a5 5 0 1 0-10 0M11 12a1 1 0 1 0 2 0a1 1 0 1 0-2 0',
  invariant: 'M12 3l8 3v6c0 5-4 8-8 9-4-1-8-4-8-9V6zM9 12l2 2 4-4',
  term: 'M3.5 18L8 6l4.5 12M5 14h6M20.5 11v7M14.5 14.5a3 3 0 1 0 6 0a3 3 0 1 0-6 0',
  step: 'M4 5h7v5H4zM13 14h7v5h-7zM7.5 10v6.5H13',
  code: 'M8 7l-5 5 5 5M16 7l5 5-5 5M13.5 5l-3 14',
  person: 'M8 8a4 4 0 1 0 8 0a4 4 0 1 0-8 0M4.5 20.5c.8-4 3.7-5.5 7.5-5.5s6.7 1.5 7.5 5.5',
  version: 'M5 12.5l4.5 4.5L19 7.5',
  comment: 'M4 5h16v11h-9l-5 4v-4H4z',
  attention: 'M12 3.5L22 20H2zM12 10v4M12 17v.1',
  down: 'M6 9l6 6 6-6',
  up: 'M6 15l6-6 6 6',
  right: 'M9 6l6 6-6 6',
  close: 'M6 6l12 12M18 6L6 18',
  plus: 'M12 5v14M5 12h14',
  minus: 'M5 12h14',
  fit: 'M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5',
} as const
export type IconName = keyof typeof PATHS

export function Icon({ name }: { name: IconName }) {
  return (
    <svg className="icon-svg" viewBox="0 0 24 24" aria-hidden="true">
      <path d={PATHS[name]} />
    </svg>
  )
}

/** FolderName is the name of a project folder, wherever it could be taken for
 * a team: with its icon, and in words for a screen reader. */
export function FolderName({ name }: { name: string }) {
  return (
    <span className="folder-name">
      <Icon name="folder" />
      <span className="sr-only">Project folder </span>
      {name}
    </span>
  )
}

export type DocKind = 'domain' | 'blueprint' | 'seed'

/** KindIcon is a document's icon in the colour of its kind. */
export function KindIcon({ kind }: { kind: DocKind }) {
  return (
    <span className={'kind-icon doc-' + kind}>
      <Icon name={kind} />
    </span>
  )
}
