---
title: Known Issues
---

This page is the single public checklist for known limitations and unfinished work in *vedi* and its showcase.

## Appearance and accessibility

- Opening the sidebar does not dim or blur the main content with a backdrop overlay.
- Keyboard focus order does not follow the visible layout when the sidebar is open. The sidebar comes before the toggle in the DOM, so tabbing from the toggle skips the sidebar and moves into the main content.
- The sidebar's no-JavaScript behavior still needs work and should remain fully usable and accessible without JavaScript. The rest of the site is intended to remain fully functional without scripts, with features such as search and diagrams treated as optional enhancements.

## Features and enhancements

- There is no author sign-off or bio block at the end of posts.
- There is no built-in series feature for grouping related posts.
- There is no prompt to add the site to the home screen after a configurable number of visits.

## Example site configuration

- The `categories` taxonomy comment in `exampleSite/hugo.toml` says it was removed, but the taxonomy is still configured and one demo post uses a category. Update the configuration and comment consistently.

## Performance and quality

- No Chrome Lighthouse audit has been run on the showcase yet. Review performance, accessibility, best practices, SEO, and PWA results and address the findings.
