---
title: Known Issues
---

This page is the single public checklist for known limitations and unfinished work in *vedi* and its showcase.

## Appearance and accessibility

- Light and dark mode follow the operating system setting. There is no manual light/dark toggle yet.
- Opening the sidebar does not dim or blur the main content with a backdrop overlay.
- Keyboard focus order does not follow the visible layout when the sidebar is open. The sidebar comes before the toggle in the DOM, so tabbing from the toggle skips the sidebar and moves into the main content.
- The site is not fully usable without JavaScript. Search requires JavaScript, sidebar keyboard handling is added by JavaScript, and the back-to-top button stays hidden. The navigation and sidebar still need a deliberate no-JavaScript fallback.
- Sidebar footer social icon hover colors are inconsistent. GitHub, LinkedIn, and Farcaster use brand colors, X and email fall back to body text, and dark-mode contrast has only been adjusted for GitHub. Review the full hover palette in light and dark mode.

## Social previews, icons, and metadata

- The showcase still uses the inherited Ed artwork for its favicon, Apple touch icon, and default share image (`assets/img/open-graph-logo.png`, 200×200). These should be replaced with properly sized images based on the showcase profile image.
- `layouts/partials/head.html` hardcodes `/favicon-96x96.png`, `/favicon.svg`, `/site.webmanifest`, and the Apple web app title `vincevarga.dev`. Some of those files are missing and return 404 on the live site, and the generated manifest lives at `/manifest.webmanifest`.
- The `params.assets` favicon, SVG icon, and Apple touch icon settings are commented out and not wired into the templates. Theme users cannot configure favicons, app icons, or manifest icon paths without editing the theme. The default share image can be set through `params.assets.logo`, but this is not documented.
- Social share previews still show the Ed wordmark, including on `vincevarga.dev`. The default Open Graph and Twitter card image should use a suitably sized *vedi* or user-provided image. Per-post images already work through `featuredImage`, so the remaining gap is the site-wide default.

## Features and enhancements

- There are no styled admonition or callout blocks for notes, warnings, errors, or alerts.
- There is no author sign-off or bio block at the end of posts.
- There is no built-in series feature for grouping related posts.
- Latest Publications on the home page lists only `recentPostsSize` posts and has no "See more" link to the full posts page.
- There is no prompt to add the site to the home screen after a configurable number of visits, and no offline cache or service worker for previously visited pages.

## Theming and styling

- Core colors and fonts are defined as CSS variables, but many colors are still hardcoded, and there is no documentation on overriding the variables for a different palette.
- The `colorScheme` option in the example configuration and documentation is not wired to any template or CSS.

## Documentation and showcase content

- The README, About page, and documentation still describe many inherited Ed features and do not clearly present the features and focus of *vedi*, such as automatic light and dark mode and the developer focus.
- The documentation needs a full restructure around the theme vision, a brief acknowledgement of Ed with a link to Credits, design principles (single CSS file, minimal optional JavaScript, light and dark appearance, glossy details), and feature demos with math, Mermaid, and GoAT examples. Examples should show source code first and then the rendered result, and the Mermaid section should note that diagrams stay light in dark mode.
- The documentation should cover RSS 2.0, Atom, and JSON Feed, including how to disable individual feeds and remove their footer links.
- Parts of the documentation and example configuration are stale, including the `first 10` Latest Publications sample and references to removed features.
- The About page still contains inherited Ed text and an outdated feature list. Review whether to rewrite it as showcase content or remove it and move anything useful into the documentation.

## Example site configuration

- The `categories` taxonomy is still configured in `exampleSite/hugo.toml`, even though the comment says it was removed and the showcase only uses tags.
- `[build.buildStats]` is enabled and `hugo_stats.json` is generated, but that file is not used by the theme.
- The copyright year in the example site configuration is hardcoded instead of generated.

## Performance and quality

- No Chrome Lighthouse audit has been run on the showcase yet. Review performance, accessibility, best practices, SEO, and PWA results and address the findings.
