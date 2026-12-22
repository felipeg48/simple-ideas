// Typed client for the Studio backend (/_si/studio/api/), same origin, cookie auth.

export type Kind = "dir" | "deck" | "lab" | "article" | "guide" | "book" | "demo" | "site" | "page" | "mindmap" | "nav"
  | "markdown" | "svg" | "css" | "json" | "image" | "other";
/** guide marks a folder that holds a guide, book or site. */
export interface Node { name: string; path: string; kind: Kind; guide?: "guide" | "book" | "site"; look?: "timeline" | "infographic"; children?: Node[] }
export interface FileData { path: string; content: string; etag: string }
/** A deck, document page, or a guide / book / site (its _nav.md or _site.md); url is its live page. */
export interface DeckInfo { path: string; title: string; files: string[]; runbook?: string; kind: Kind; url: string; guide?: string }
/** The live class of a course (Class mode): running or not, its links. */
export interface ClassState { course: string; running: boolean; lan?: boolean; dashboard?: string; learners?: string; teacher?: string; qr?: string; note?: string }
export interface Problem { file: string; line: number; msg: string }
export interface Slide {
  index: number; file: string; line: number; title: string; topic: number; minutes: number;
  layout?: string; transition?: string; background?: string; class?: string; eyebrow?: string;
  words?: number; clicks?: number; steps?: number;
}
export interface Check { problems: Problem[]; slides: Slide[]; minutes: number; steps: number; canvases: number; kind?: Kind; maps?: number; topics?: number }
export interface Rules {
  directives: Record<string, string>; layouts: string[]; transitions: string[]; metaKeys: string[];
  /** one-line help per directive and front-matter key */
  help?: Record<string, string>;
  /** accepted values per directive or key ("kinds": alert / badge kinds after a ·) */
  values?: Record<string, string[]>;
  /** directives and keys whose value is a workspace path */
  paths?: string[];
}

/** ApiError carries the HTTP status and the decoded JSON body (if any). */
export class ApiError extends Error {
  constructor(public status: number, public body: any) {
    super((body && body.error) || `HTTP ${status}`);
  }
}

const base = "/_si/studio/api/";
const q = (p: string) => encodeURIComponent(p);

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const r = await fetch(base + path, {
    method,
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await r.text();
  let data: any = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = { error: text.trim() || r.statusText }; }
  if (!r.ok) throw new ApiError(r.status, data);
  return data as T;
}

export const api = {
  tree: () => call<Node>("GET", "tree"),
  read: (path: string) => call<FileData>("GET", `file?path=${q(path)}`),
  write: (path: string, content: string, etag: string) =>
    call<{ etag: string }>("PUT", `file?path=${q(path)}`, { content, etag }),
  create: (path: string, dir: boolean, content = "") =>
    call<{ path: string; etag?: string }>("POST", "create", { path, content, dir }),
  rename: (from: string, to: string) => call<unknown>("POST", "rename", { from, to }),
  remove: (path: string) => call<unknown>("DELETE", `file?path=${q(path)}`),
  decks: () => call<DeckInfo[]>("GET", "decks"),
  class: (course: string) => call<ClassState>("GET", `class?course=${q(course)}`),
  classStart: (course: string, lan: boolean, stop = false) => call<ClassState>("POST", "class", { course, lan, stop }),
  check: (deck: string) => call<Check>("GET", `check?deck=${q(deck)}`),
  rules: () => call<Rules>("GET", "rules"),
  checkAll: () => call<{ problems: Problem[]; checked: number }>("GET", "checkall"),
  build: (pdf: boolean) => call<{ code: number; output: string; url: string }>("POST", "build", { pdf }),
  /** mindmap redraws a mind map from text (a page, or the ```mindmap fence holding line), applying op first if given. */
  mindmap: (path: string, text: string, line: number, op: unknown) => call<any>("POST", "mindmap", { path, text, line, op }),
  /** diagram redraws the diagram fence holding line (0: a diagram page's first), applying op first if given. */
  diagram: (path: string, text: string, line: number, select: string, op: unknown) => call<any>("POST", "diagram", { path, text, line, select, op }),
  /** diagramExport writes the diagram fence holding line beside the file as <name>-<kind>.png|svg|gif|mp4. */
  diagramExport: (path: string, text: string, line: number, format: string) => call<{ code: number; output: string; file: string }>("POST", "diagram/export", { path, text, line, format }),
  /** diagramCopy is the diagram fence holding line as Mermaid or PlantUML text, with what the format cannot say. */
  diagramCopy: (path: string, text: string, line: number, format: "mermaid" | "plantuml") => call<{ text: string; warnings: string[]; kind: string }>("POST", "diagram/copy", { path, text, line, format }),
  /** codewin redraws the code window (or show) holding line, applying op first if given. */
  codewin: (path: string, text: string, line: number, op: unknown) => call<any>("POST", "codewin", { path, text, line, op }),
  /** motion reads an SVG canvas as frames, applying op first if given (internal/motion). */
  motion: (path: string, text: string, op: unknown) => call<any>("POST", "motion", { path, text, op }),
  /** video draws a video edit's preview from text, applying a dragged callout's move first if given. */
  video: (path: string, text: string, move: unknown) => call<any>("POST", "video", { path, text, move }),
  /** videoBuild starts si build of the saved video edit; videoBuildState reports it. */
  videoBuild: (path: string) => call<any>("POST", "video/build", { path }),
  videoBuildState: (path: string) => call<any>("GET", `video/build?path=${q(path)}`),
  /** codewinExport runs si code on the saved file: png, svg or gif next to it. */
  gitStatus: () => call<{ git: boolean; repo: boolean; install?: string; more?: string; branch?: string; files?: { path: string; status: string; staged: boolean }[] }>("GET", "git/status"),
  gitDiff: (path: string) => call<{ diff: string }>("GET", `git/diff?path=${q(path)}`),
  gitLog: (path: string) => call<{ commits: { hash: string; short: string; author: string; date: string; subject: string }[] }>("GET", `git/log?path=${q(path)}`),
  gitShow: (path: string, rev: string) => call<{ text: string }>("GET", `git/show?path=${q(path)}&rev=${q(rev)}`),
  gitCommit: (message: string, paths: string[]) => call<{ commit: string }>("POST", "git/commit", { message, paths }),
  gitInit: () => call<{ repo: boolean }>("POST", "git/init", {}),
  gitBranches: () => call<{ current: string; branches: string[]; upstream?: string; ahead?: string; behind?: string; remote: boolean }>("GET", "git/branches"),
  gitBranch: (name: string, create: boolean) => call<{ current: string }>("POST", "git/branch", { name, create }),
  gitPull: () => call<{ ok: boolean }>("POST", "git/pull", {}),
  gitPush: () => call<{ ok: boolean }>("POST", "git/push", {}),
  cardExport: (path: string, format: string) => call<{ code: number; output: string; dir: string }>("POST", "card/export", { path, format }),
  codewinExport: (path: string, format: string, id: string) => call<{ code: number; output: string }>("POST", "codewin/export", { path, format, id }),
  /** themeSpec: token groups, tokens with their kind, the built-in themes' values. */
  themeSpec: () => call<any>("GET", "theme/spec"),
  /** theme applies op (a token's value in a mode, or the name / extends) to a theme file's text; back come the text, values, checks and the preview. */
  theme: (path: string, text: string, op: unknown) => call<any>("POST", "theme", { path, text, op }),
  themeNew: (name: string, from: string) => call<{ path: string }>("POST", "theme/new", { name, from }),
  /** themeLogo: a theme from a logo (a workspace path, or base64 data from the browser); create writes themes/<name>.css. */
  themeLogo: (logo: { path?: string; data?: string }, name: string, create: boolean) =>
    call<{ path: string; name?: string; palette?: { hex: string; weight: number }[]; light?: Record<string, string>; dark?: Record<string, string> }>(
      "POST", "theme/logo", { ...logo, name, create }),
  themeUse: (path: string) => call<{ conf: string; theme: string }>("POST", "theme/use", { path }),
  starter: (kind: string, path: string, title: string) =>
    call<{ created: string[]; open: string }>("POST", "starter", { kind, path, title }),
};

/** deckURL is the live-rendered page of a deck: "talks/a.md" → "/talks/a.html". */
export const deckURL = (deck: string) => "/" + deck.replace(/\.(md|adoc)$/i, "") + ".html";

/** pageURL is the live page of a deck or document (a guide's nav file opens its first page). */
export const pageURL = (d: DeckInfo) => d.url || deckURL(d.path);

/** isSlides: the kind is shown as slides (the preview follows the cursor's slide). */
export const isSlides = (k?: Kind | null) => k === "deck";

/** isMarkdownKind: an si source file (deck, any document, a nav file) or plain Markdown. */
export const isMarkdownKind = (k: Kind) =>
  !["dir", "svg", "css", "json", "image", "other"].includes(k); // every page kind (greeting, flashcard, design, …) is Markdown text

/** kindLabel names a kind for people. */
export const kindLabel: Record<string, string> = {
  deck: "Slides", lab: "Lab", article: "Article", guide: "Guide page", book: "Book page", demo: "Demo script",
  site: "Site", page: "Site page", mindmap: "Mind map", nav: "Navigation", markdown: "Markdown", svg: "SVG", css: "CSS", json: "JSON",
  image: "Image", other: "Text",
};
