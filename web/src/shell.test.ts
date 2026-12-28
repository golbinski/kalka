import { afterEach, describe, expect, it } from "vitest";
import { externalHref, tellShellReady } from "./shell";

// Minimal stand-in for an element inside a link.
function link(href: string | null): Element {
  const a = { getAttribute: (n: string) => (n === "href" ? href : null) };
  return {
    closest: (s: string) => (s === "a" ? a : null),
  } as unknown as Element;
}

describe("externalHref", () => {
  it("sends other sites outside and keeps the page routes", () => {
    expect(externalHref(link("https://example.org/x"))).toBe(
      "https://example.org/x",
    );
    expect(externalHref(link("HTTP://example.org"))).toBe("HTTP://example.org");
    expect(externalHref(link("#/team"))).toBeNull();
    expect(externalHref(link("mailto:a@b.example"))).toBeNull();
    expect(externalHref(link(null))).toBeNull();
    expect(externalHref(null)).toBeNull();
    expect(externalHref(link(location.origin + "/x"))).toBeNull();
  });
});

describe("tellShellReady", () => {
  const w = window as unknown as Record<string, unknown>;
  afterEach(() => {
    document.cookie = "kalka_window=; max-age=0";
    delete w.webkit;
    delete w.chrome;
  });
  it("tells the window, on each system, and nobody else", () => {
    const said: string[] = [];
    const post = (as: string) => ({
      postMessage: (m: string) => void said.push(as + " " + m),
    });
    w.webkit = { messageHandlers: { external: post("webkit") } };
    tellShellReady();
    expect(said).toEqual([]);
    document.cookie = "kalka_window=1";
    tellShellReady();
    w.chrome = { webview: post("webview2") };
    tellShellReady();
    expect(said).toEqual([
      "webkit wails:runtime:ready",
      "webview2 wails:runtime:ready",
    ]);
    delete w.chrome;
    delete w.webkit;
    expect(() => tellShellReady()).not.toThrow();
  });
});
