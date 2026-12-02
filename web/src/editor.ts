// The mapping editor: a plain textarea with a line gutter, live checking
// and a diagnostics list. Syntax colouring and inline squiggles are task
// CD-1403; schema-aware completion is CD-1404.

import { check, type CheckResponse, type Diagnostic } from "./api.js";

const CHECK_DELAY_MS = 150;

export class Editor {
  private timer: number | undefined;
  private inflight: AbortController | undefined;

  constructor(
    private source: HTMLTextAreaElement,
    private gutter: HTMLElement,
    private list: HTMLUListElement,
    private blocked: HTMLElement,
    private status: HTMLElement,
  ) {
    source.addEventListener("input", () => this.changed());
    source.addEventListener("scroll", () => (gutter.scrollTop = source.scrollTop));
    source.addEventListener("keydown", (e) => this.keydown(e));
    this.changed();
  }

  setText(text: string): void {
    this.source.value = text;
    this.changed();
  }

  private keydown(e: KeyboardEvent): void {
    if (e.key !== "Tab") return;
    e.preventDefault();
    const { selectionStart: s, selectionEnd: end, value } = this.source;
    this.source.value = value.slice(0, s) + "  " + value.slice(end);
    this.source.selectionStart = this.source.selectionEnd = s + 2;
    this.changed();
  }

  private changed(): void {
    this.renderGutter([]);
    window.clearTimeout(this.timer);
    this.timer = window.setTimeout(() => void this.runCheck(), CHECK_DELAY_MS);
  }

  private async runCheck(): Promise<void> {
    this.inflight?.abort();
    const ctl = new AbortController();
    this.inflight = ctl;
    try {
      const res = await check(this.source.value, ctl.signal);
      this.show(res);
    } catch (err) {
      if ((err as Error).name === "AbortError") return;
      this.status.textContent = "check failed: " + (err as Error).message;
    }
  }

  private show(res: CheckResponse): void {
    this.list.replaceChildren(...res.diagnostics.map((d) => this.item(d)));
    this.renderGutter(res.diagnostics.map((d) => d.line));
    if (res.blocked) {
      this.blocked.hidden = false;
      this.blocked.textContent = `Checking stopped early: ${res.blocked.message}`;
    } else {
      this.blocked.hidden = true;
    }
    const verdict = res.ok ? "no errors" : res.diagnostics.length ? `${res.diagnostics.length} error` : "incomplete";
    this.status.textContent = `${verdict} · ${res.elapsedMs.toFixed(1)} ms`;
  }

  private item(d: Diagnostic): HTMLLIElement {
    const li = document.createElement("li");
    const code = document.createElement("code");
    code.textContent = d.code;
    const where = document.createElement("div");
    where.className = "where";
    where.textContent = `line ${d.line}, column ${d.col} · ${d.phase}`;
    li.append(code, document.createTextNode(d.message), where);
    li.addEventListener("click", () => this.jump(d.line, d.col));
    return li;
  }

  // jump moves the caret to a line and column. Columns count code points,
  // as the compiler does, so astral characters need care.
  private jump(line: number, col: number): void {
    const lines = this.source.value.split("\n");
    let offset = 0;
    for (let i = 0; i < line - 1 && i < lines.length; i++) offset += lines[i].length + 1;
    const target = Array.from(lines[line - 1] ?? "").slice(0, col - 1).join("").length;
    this.source.focus();
    this.source.selectionStart = this.source.selectionEnd = offset + target;
  }

  private renderGutter(badLines: number[]): void {
    const count = this.source.value.split("\n").length;
    const bad = new Set(badLines);
    const frag = document.createDocumentFragment();
    for (let i = 1; i <= count; i++) {
      const span = document.createElement("span");
      span.textContent = String(i);
      if (bad.has(i)) span.className = "bad";
      frag.append(span, document.createTextNode("\n"));
    }
    this.gutter.replaceChildren(frag);
  }
}
