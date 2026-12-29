---
title: Known Issues
---

This page lists known limitations and unfinished work in *vedi* and its showcase, including open theme-related items from the project TODO list.

## Appearance

- Light and dark mode follow the operating system setting. There is no manual light/dark toggle yet.

## Feeds

- The showcase publishes RSS 2.0, Atom, and JSON feeds. RSS is the format most feed readers and services support. Atom and JSON are inherited from the Ed theme, and whether they are worth keeping is still being reviewed. All three remain enabled for now.

## Documentation and feature list

- The README, About page, and documentation still describe many inherited Ed features. They do not yet clearly list the new features of *vedi* (such as automatic light and dark mode) or explain the theme's focus on software developers.

## Example site configuration

- The `categories` taxonomy is still configured in `exampleSite/hugo.toml`, even though the comment says it was removed and the showcase only uses tags.
- `[build.buildStats]` is enabled and `hugo_stats.json` is generated, but that file is not used by the theme.
- The copyright year in the example site configuration is hardcoded instead of generated.
