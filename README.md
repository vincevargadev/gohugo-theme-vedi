<h1 align=center>vedi | <a href="https://vedi.vincevarga.dev/">Demo</a></h1>

*vedi* is a lightweight, modern [Hugo](https://gohugo.io/) theme for software
developers and other technical writers. It gives you a fast, responsive blog
with clean typography and useful defaults without a frontend framework or a
complicated asset pipeline.

*vedi* is a fork of the [Ed theme](https://github.com/sergeyklay/gohugo-theme-ed)
by [Serghei Iakovlev](https://serghei.blog/). Ed is itself based on the
[Jekyll Ed theme](https://github.com/minicomp/ed) by
[Alex Gil](https://github.com/elotroalex) and the Poole and Lanyon base themes
by [Mark Otto](https://github.com/mdo). See the
[Credits](https://vedi.vincevarga.dev/credits/) page for the full attribution.

<p align="center">
  <img src="exampleSite/content/documentation/desktop-light-sidebar-open.webp" alt="vedi desktop light theme with the sidebar open" width="860">
</p>

## Features

- Responsive layout with a sidebar and a fixed masthead
- Automatic light and dark appearance, with an optional System / Light / Dark selector
- Syntax highlighting with separate light and dark Chroma colors
- Inline and display LaTeX math through MathJax, including `mhchem` chemistry
- Mermaid diagrams and GoAT ASCII diagrams
- Callout blocks for notes, tips, important details, warnings, and cautions
- Client-side search powered by Lunr
- Tags, categories, tag pages, and pagination
- RSS 2.0, Atom, and JSON Feed output
- Open Graph, Twitter Card, and Schema.org metadata
- Per-page social share images generated automatically from page titles
- One source image can generate the sidebar image, masthead image, favicons, app icons, logo, and share card through Hugo image processing
- Configurable sidebar footer, social links, feed links, and sidebar visibility
- Automatic table of contents in the sidebar or as a shortcode
- Heading anchor links and footnotes
- Custom head and script partials for small additions
- Plain CSS and minimal vanilla JavaScript, with no Node.js build step

## Screenshots

Desktop:

| Light, sidebar open | Light, sidebar closed |
| --- | --- |
| <img src="exampleSite/content/documentation/desktop-light-sidebar-open.webp" alt="Desktop light theme with sidebar open"> | <img src="exampleSite/content/documentation/desktop-light-sidebar-closed.webp" alt="Desktop light theme with sidebar closed"> |
| **Dark, sidebar open** | **Dark, sidebar closed** |
| <img src="exampleSite/content/documentation/desktop-dark-sidebar-open.webp" alt="Desktop dark theme with sidebar open"> | <img src="exampleSite/content/documentation/desktop-dark-sidebar-closed.webp" alt="Desktop dark theme with sidebar closed"> |

Mobile:

| Light, sidebar open | Light, sidebar closed |
| --- | --- |
| <img src="exampleSite/content/documentation/mobile-light-sidebar-open.webp" alt="Mobile light theme with sidebar open" width="220"> | <img src="exampleSite/content/documentation/mobile-light-sidebar-closed.webp" alt="Mobile light theme with sidebar closed" width="220"> |
| **Dark, sidebar open** | **Dark, sidebar closed** |
| <img src="exampleSite/content/documentation/mobile-dark-sidebar-open.webp" alt="Mobile dark theme with sidebar open" width="220"> | <img src="exampleSite/content/documentation/mobile-dark-sidebar-closed.webp" alt="Mobile dark theme with sidebar closed" width="220"> |

## Updating screenshots

Screenshots are captured by a small Go program in `scripts/screenshots`. Run it
from the repository root:

```bash
go run ./scripts/screenshots
```

Requirements:

- Hugo on `PATH`
- Google Chrome or Chromium on macOS, or available as `google-chrome`, `chromium`, or `chrome` on Linux, or set `CHROME_PATH`
- ImageMagick's `magick` command on `PATH`

The script builds `exampleSite` into a temporary directory, serves it on
localhost, and drives headless Chrome through the DevTools Protocol. It captures
desktop `1440x900` and mobile `390x844` views in light and dark mode with the
sidebar open and closed, then uses ImageMagick to update the documentation
screenshots, `exampleSite/content/documentation/screenshot-home.png`,
`images/screenshot.png`, and `images/tn.png`.

Pass `-url` to capture an already-running site instead of building the example
site. Other flags include `-repo`, `-chrome`, and `-out-root`.

## Installing and using vedi

The theme requires Hugo 0.173.2 or newer and can be installed as a Hugo Module.
Start with the showcase configuration in
[`exampleSite/hugo.toml`](https://github.com/vincevargadev/gohugo-theme-vedi/blob/main/exampleSite/hugo.toml)
and remove any demo content you do not want to publish.

Read the [documentation](https://vedi.vincevarga.dev/documentation/) for
installation, configuration, image processing, CSS variables, content syntax,
feeds, and template overrides. The
[Known Issues](https://vedi.vincevarga.dev/known-issues/) page lists current
limitations and unfinished work.

## License

*vedi* is licensed under the MIT License. See the [LICENSE](LICENSE) file for
more information.
