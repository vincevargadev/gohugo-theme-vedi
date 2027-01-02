---
title: Documentation
description: Install, configure, and use the vedi Hugo theme for technical writing.
author: Vince Varga
featuredImage: screenshot-home.png
math: true
mermaid: true
---

{{< toc >}}

---

## What is *vedi*?

*vedi* is a lightweight, modern [Hugo](https://gohugo.io/) theme for software
developers and other technical writers. It gives you a fast, responsive blog
with clean typography and useful defaults without a frontend framework or a
complicated asset pipeline.

*vedi* is a fork of the [Ed theme](https://github.com/sergeyklay/gohugo-theme-ed).
It keeps Ed's focus on readable, durable writing while adding automatic light
and dark appearance, client-side search, syntax highlighting, mathematics,
diagrams, and RSS, Atom, and JSON feeds. See the
[Credits]({{< relref "/credits" >}}) page for the people and projects that made
it possible.

### Design principles

- **Small and readable.** One plain CSS stylesheet handles the layout and
  theming, with a separate generated Chroma stylesheet for syntax highlighting.
  There is no Sass build step, Node.js dependency, or bundled JavaScript
  framework.
- **Minimal JavaScript.** Vanilla JavaScript adds sidebar behavior, search, and
  the back-to-top button. MathJax and Mermaid load only when enabled on pages
  that use them.
- **Light and dark by default.** Colors follow the operating system with
  `prefers-color-scheme`. An optional three-way System / Light / Dark selector
  in the sidebar footer lets visitors override the OS preference, and
  `showColorSchemeToggle = false` hides it for sites that only want the
  operating-system setting.
- **Developer content first.** Fenced code blocks, LaTeX math, Mermaid
  diagrams, GoAT ASCII diagrams, tags, feeds, and page metadata are built in.
- **Hugo native.** Content is Markdown, templates are Hugo templates, and the
  theme installs as a Hugo Module.

### Included features

- Responsive layout with a sidebar and a fixed masthead
- Automatic light and dark appearance with an optional three-way theme selector
- Syntax highlighting with separate light and dark Chroma colors
- Inline and display LaTeX math through MathJax, including `mhchem` chemistry
- Mermaid diagrams and GoAT ASCII diagrams
- Callout blocks for notes, tips, important details, warnings, and cautions
- Client-side search powered by Lunr
- Tags, categories, tag pages, and pagination
- RSS 2.0, Atom, and JSON Feed output
- Open Graph, Twitter Card, and Schema.org metadata
- Automatic per-page social share images generated with Hugo image processing
- Table of contents support on pages and in the sidebar
- Sidebar footer social links and feed links
- Custom head and script partials for small additions

### Screenshots

Desktop views:

| Light, sidebar open | Light, sidebar closed |
| --- | --- |
| {{< img src="desktop-light-sidebar-open.webp" alt="vedi home page in light mode with the sidebar open" link="true" >}} | {{< img src="desktop-light-sidebar-closed.webp" alt="vedi home page in light mode with the sidebar closed" link="true" >}} |
| **Dark, sidebar open** | **Dark, sidebar closed** |
| {{< img src="desktop-dark-sidebar-open.webp" alt="vedi home page in dark mode with the sidebar open" link="true" >}} | {{< img src="desktop-dark-sidebar-closed.webp" alt="vedi home page in dark mode with the sidebar closed" link="true" >}} |

Mobile views:

| Light, sidebar open | Light, sidebar closed |
| --- | --- |
| {{< img src="mobile-light-sidebar-open.webp" alt="vedi mobile home page in light mode with the sidebar open" width="180" link="true" >}} | {{< img src="mobile-light-sidebar-closed.webp" alt="vedi mobile home page in light mode with the sidebar closed" width="180" link="true" >}} |
| **Dark, sidebar open** | **Dark, sidebar closed** |
| {{< img src="mobile-dark-sidebar-open.webp" alt="vedi mobile home page in dark mode with the sidebar open" width="180" link="true" >}} | {{< img src="mobile-dark-sidebar-closed.webp" alt="vedi mobile home page in dark mode with the sidebar closed" width="180" link="true" >}} |

---

## Prerequisites and installation

### Requirements

- [Hugo](https://gohugo.io/installation/) 0.173.2 or newer
- [Go](https://go.dev/doc/install) 1.27.5 or newer when using Hugo Modules
- Git and a terminal

Check your installed versions:

```bash
hugo version
go version
```

### Create a Hugo site

Create a new site and initialize Hugo Modules in the project directory:

```bash
hugo new site my-site
cd my-site
git init
hugo mod init github.com/<your_user>/<your_project>
```

Add the theme to the end of `hugo.toml`:

```toml
[module]
  [[module.imports]]
    path = 'github.com/vincevargadev/gohugo-theme-vedi'
```

Download the module:

```bash
hugo mod get github.com/vincevargadev/gohugo-theme-vedi
```

For a complete starting point, copy
[`exampleSite/hugo.toml`](https://github.com/vincevargadev/gohugo-theme-vedi/blob/main/exampleSite/hugo.toml)
into your project root, then review its settings. You can also copy pages from
[`exampleSite/content`](https://github.com/vincevargadev/gohugo-theme-vedi/tree/main/exampleSite/content)
to try the theme immediately. Remove any demo content you do not want to
publish.

The `exampleSite/hugo.toml` uses the production URL
`https://vedi.vincevarga.dev/`. Replace `baseURL` with your own site address.

### Run the local server

Start Hugo with drafts enabled:

```bash
hugo server --buildDrafts
```

Open the local URL printed by Hugo, usually
`http://localhost:1313/`. The showcase home page should look like this:

{{< img src="screenshot-home.png" alt="The vedi showcase home page" link="true" >}}

For a production build:

```bash
HUGO_ENV=production hugo --gc --minify
```

---

## Project structure and pages

A typical site using *vedi* looks like this:

```text
my-site/
  assets/
    img/
      profile.webp
  content/
    _index.md
    posts/
      _index.md
      my-post.md
    search.md
    tags/
      _index.md
  layouts/
    partials/
      custom-head.html
      custom-scripts.html
  static/
  hugo.toml
```

- `content/` holds Markdown pages and page bundles.
- `layouts/` holds optional template overrides. Files placed here replace files
  with the same path in the theme.
- `assets/` holds resources processed by Hugo Pipes, such as `img/profile.webp`
  and optional custom logo or share images.
- `static/` holds files copied to the output as-is, such as a CV or a custom
  icon you want to override directly.
- `hugo.toml` configures the site, menus, feeds, taxonomies, and theme
  parameters.

### Sections and regular pages

A directory inside `content/` is a section. For example, `content/posts/` is the
posts section. The `_index.md` file in a section supplies its title and
description and renders at the top of the section listing page.

Create a new post from the command line:

```bash
hugo new content posts/my-new-post.md
```

*vedi* ships an archetype with the common fields already filled in as a
starting point.

### Page bundles

Use a leaf bundle when a page has its own images or files. Create a directory
with an `index.md` file and keep page resources next to it:

```text
content/
  posts/
    my-post/
      index.md
      diagram.png
      cover.webp
```

The page can then refer to those resources with relative links such as
`![Diagram](diagram.png)` or use one as its cover and social preview image
with `featuredImage: cover.webp` in the front matter. Posts render the
featured image as a cover below the post metadata, and social metadata uses
the same image. Set `featuredImageAlt` to supply alt text for the cover.

The documentation page itself is a leaf bundle. Its `screenshot-home.png` file
lives next to `index.md` and is used as the page's featured image.

---

## Configuration

The showcase configuration in `exampleSite/hugo.toml` is the best reference.
This section covers the settings most sites need.

### Basic site settings

```toml
baseURL = 'https://example.com/'
title = 'My Site'
copyright = '© {year} Your Name'
enableRobotsTXT = true

[params]
  description = 'A short site description used in meta tags and feeds.'
  keywords = ['hugo', 'software', 'writing']
  tagline = 'Notes on software and other things'
  mastheadTitle = 'My Site'
  mastheadTitleImage = true
  sidebarIntro = 'Hello, <em>reader</em>'
  sidebarTagline = 'A short introduction in the sidebar.'
  footer = 'Built with <a href="https://github.com/vincevargadev/gohugo-theme-vedi">vedi</a>. &copy; {year}'

  # Optional: generate icons, images, logo, and share card from one source.
  [params.assets]
    sourceImage = '/img/profile.webp'
```

### Theme parameters

| Parameter | Default or example | Purpose |
| --- | --- | --- |
| `description` | Site description | Used in meta descriptions, feeds, and manifest data. |
| `keywords` | List of strings | Fallback meta keywords when a page has no `keywords` or `tags`. |
| `tagline` | Short tagline | Used as the manifest `short_name` and the home page share card subtitle. |
| `sidebarImage` | None | Explicit sidebar image path, relative to `assets/` or `static/`. Optional when `assets.sourceImage` is set. |
| `mastheadTitle` | Site name | Link text in the fixed masthead. |
| `mastheadTitleImage` | None | Set to `true` to generate a round masthead image from `assets.sourceImage`, or set an explicit image path relative to `assets/` or `static/`. |
| `sidebarIntro` | HTML string | Intro line in the sidebar. HTML is allowed. |
| `sidebarTagline` | HTML string | Description below the sidebar intro. HTML is allowed. |
| `footer` | HTML string | Footer text in the sidebar. Supports HTML. `{year}` is replaced with the current year and `&copy;` with `©`. |
| `showSidebarFooter` | `true` | Set to `false` to hide the sidebar footer text. |
| `showColorSchemeToggle` | `true` | Set to `false` to hide the sidebar System / Light / Dark selector and omit its before-paint script. |
| `mainSections` | `['posts']` | Sections included in the home page, feeds, and search index. |
| `dateFormat` | `'January 02, 2006'` | Date format on pages and post listings. Hugo time layout syntax applies. |
| `dateFormatToc` | `'2006.01.02'` | Date format in the Latest posts list and term lists. |
| `readmore` | `true` | Show a Read more link when a post has a summary divider. |
| `feedSize` | `25` | Number of items in each feed. |
| `recentPostsSize` | `6` | Number of posts shown in the Latest posts list. |
| `assets.sourceImage` | None | Source image under `assets/` used to generate missing images and icons with Hugo image processing. |
| `assets.favicon` | None | Optional favicon path relative to `static/`. Defaults to a generated 96×96 PNG when `sourceImage` is set, or `/favicon.ico` otherwise. |
| `assets.svgicon` | None | Optional SVG icon path relative to `static/`. |
| `assets.apple_touch_icon` | None | Optional 180×180 Apple touch icon path relative to `static/`. Generated from `sourceImage` when omitted. |
| `assets.icon_192` | None | Optional 192×192 manifest icon path relative to `static/`. Generated from `sourceImage` when omitted. |
| `assets.icon_512` | None | Optional 512×512 manifest icon path relative to `static/`. Generated from `sourceImage` when omitted. |
| `assets.logo` | `/img/open-graph-logo.png` | Square logo under `assets/` used for Schema.org metadata and feed icons, resized to 96×96. Generated from `sourceImage` when omitted. |
| `assets.perPageShareImages` | `true` | Set to `false` to reuse the home page share card for every page without a `featuredImage`, instead of generating a card per page. |
| `assets.shareFont` | None | Optional TrueType font under `assets/` used for generated share card text. Defaults to Hugo's built-in Go Regular font. |
| `assets.shareImage` | None | Optional site-wide 1200×630 Open Graph and Twitter card image under `assets/`. Overrides generated cards when set. |
| `assets.disable_fingerprinting` | `false` | Set to `true` to skip asset integrity hashes. |

### Site images and icons

For most sites, add one square image under `assets/` and point
`params.assets.sourceImage` at it:

```toml
[params]
  mastheadTitleImage = true

  [params.assets]
    sourceImage = '/img/profile.webp'
```

Hugo then generates every image the theme needs from that single file:

- A 240×240 WebP sidebar image
- An 80×80 WebP masthead image when `mastheadTitleImage = true`
- A 96×96 PNG favicon, 180×180 Apple touch icon, and 192×192 and 512×512 home screen icons
- A 512×512 square logo, plus a 96×96 copy for feeds and Schema.org metadata
- A 1200×630 home page share card with the masthead title, tagline, and a circular crop of the source image

Purpose-specific settings override the generated image. Icon override paths
are served from `static/`, while `assets.logo` and `assets.shareImage` are
resolved from `assets/`. When no `sourceImage` is configured, the theme falls
back to its built-in icons, logo, and share card. Per-page `featuredImage`
resources still take precedence for that page's cover and social preview.

### Social share images

When `assets.sourceImage` is configured, *vedi* generates `1200x630` JPEG
social preview cards with Hugo image processing. The card contains:

- A pre-built dark background image with a red accent bar on the left
- A circular crop of `assets.sourceImage` on the right
- A title in the upper left area
- A smaller subtitle below the title

The text is filled in automatically:

- **Home page:** the title is `params.mastheadTitle` (falling back to the site
  title), and the subtitle is `params.tagline` (falling back to the site
  description).
- **Other pages and posts:** the title is the page title, and the subtitle is
  `params.mastheadTitle` (falling back to the site title). Long titles wrap to
  fit the left side of the card, and very long titles are truncated.

By default every page without a `featuredImage` gets its own generated card,
which means `og:image` and `twitter:image` point to a page-specific image.
Pages with a page bundle `featuredImage` continue to use that image instead.
Setting `params.assets.shareImage` supplies one explicit image for the whole
site and skips generated cards.

The card text uses Hugo's built-in Go Regular font by default. To use another
font, place a TrueType font file under `assets/` and set its path:

```toml
[params.assets]
  shareFont = '/fonts/YourFont-Regular.ttf'
```

Each generated card is a small JPEG (roughly 35 to 55 KB in the showcase).
Generating one per page adds disk usage and build time proportional to the
number of pages. On the showcase example site, per-page cards add about
1.4 MiB of generated images compared with reusing the home card. If that
becomes a problem, opt out and reuse the home card everywhere:

```toml
[params.assets]
  perPageShareImages = false
```

With per-page generation disabled, every page without a `featuredImage` uses
the same `1200x630` home page card. The opt-out only affects generated cards;
explicit `featuredImage` and `assets.shareImage` images are still used.

### Author and social links

Author metadata is used in page metadata, Schema.org data, feeds, and
`humans.txt`.

```toml
[params.author]
  name = 'Your Name'
  email = 'you@example.com'
  github = 'your-github-handle'
  twitter = 'your-x-handle'
  location = 'Your City'

[params.social]
  github = 'https://github.com/your-name'
  linkedin = 'https://linkedin.com/in/your-name'
  x = 'https://x.com/your-name'
  farcaster = 'https://farcaster.xyz/your-name'
  email = 'you@example.com'
```

Each `[params.social]` entry is optional. The corresponding icon appears in the
sidebar footer only when the value is set.

### Menus

The sidebar navigation comes from `[menus.main]`. Use `pageRef` for internal
pages and `url` for external links:

```toml
[[menus.main]]
  identifier = 'home'
  name = 'Home'
  pageRef = '/'
  weight = 1

[[menus.main]]
  identifier = 'posts'
  name = 'Posts'
  pageRef = '/posts'
  weight = 2

[[menus.main]]
  identifier = 'search'
  name = 'Search'
  pageRef = '/search'
  weight = 3

[[menus.main]]
  identifier = 'github'
  name = 'GitHub Project'
  url = 'https://github.com/vincevargadev/gohugo-theme-vedi/'
  weight = 20
  params = { external = true }
```

Setting `params = { external = true }` opens the link in a new tab and adds
`rel="noopener noreferrer"`.

Feeds use a separate `[menus.feeds]` menu. See [Feeds](#feeds) below.

### Taxonomies and output formats

The showcase uses tags and also keeps categories available for posts:

```toml
[taxonomies]
  tag = 'tags'
  category = 'categories'

[outputs]
  home = ['html', 'rss', 'manifest', 'atom', 'jsonfeed', 'json', 'humanstxt']
  page = ['html']
  rss = ['rss']
  section = ['html', 'rss', 'atom', 'jsonfeed']
  taxonomy = ['html', 'rss']
  term = ['html', 'rss']
```

The output format definitions for Atom, JSON Feed, manifest, and `humans.txt`
live in `exampleSite/hugo.toml`. Copy them when you want those outputs enabled.

### Custom head and scripts

*vedi* provides two empty partials that you can override in your project:

- `layouts/partials/custom-head.html` is inserted near the end of `<head>`.
- `layouts/partials/custom-scripts.html` is inserted before the theme scripts.

Use them for analytics, custom styles, verification tags, or small scripts
without forking the theme.

---

## Content and front matter

All content files use YAML front matter by default. A typical post looks like
this:

```yaml
---
title: "Understanding HTTP Caching"
date: 2026-06-15
lastmod: 2026-06-20
description: "A practical guide to cache headers, revalidation, and CDNs."
tags:
  - http
  - networking
  - caching
categories:
  - Tutorials
author: Your Name
math: false
mermaid: false
toc: false
featuredImage: cover.webp
---

A short summary can go before the `<!--more-->` divider.

<!--more-->

The rest of the article starts here.
```

### Common front matter fields

| Field | Purpose |
| --- | --- |
| `title` | Page title used in headings, browser tabs, feeds, and metadata. |
| `date` | Post date. |
| `lastmod` | Last update date. Shown when it is later than `date`. |
| `draft` | Drafts are skipped in production builds unless built with `--buildDrafts`. |
| `description` | Meta description, Open Graph description, and summary fallback. |
| `summary` | Alternative description used when `description` is not set. |
| `tags` | Tag terms. Tags appear on posts and create tag pages. |
| `categories` | Category terms. Categories appear on posts when the taxonomy is configured. |
| `author` | One author name or a list of author names. |
| `pageTitle` | Heading override that leaves `title` unchanged for browser titles and metadata. |
| `toc` | Set to `true` to render the table of contents in the sidebar instead of the normal sidebar. |
| `math` | Set to `true` to load MathJax on the page. |
| `mermaid` | Set to `true` to load Mermaid on pages with Mermaid diagrams. |
| `featuredImage` | Page bundle resource used as the post cover image and for social preview images and Schema.org data. |
| `featuredImageAlt` | Alt text for the cover image. Defaults to the page title. |
| `private` | Omits the page from the search index and Schema.org output. |
| `searchable` | Set to `false` to keep a page out of the search index. |
| `semanticType` | Set to `about` to use `AboutPage` in Schema.org output. |
| `lang` | Language code applied to the article element. |
| `keywords` | Overrides the site keywords for this page's meta keywords. |

### Summary divider

Place `<!--more-->` in a post to control the summary shown on listing pages.
The content before the divider becomes the summary, and the Read more link
appears when `readmore = true` and the post is truncated.

### Authors and metadata

Set a site-wide default author in `hugo.toml`:

```toml
[params.author]
  name = 'Your Name'
  email = 'you@example.com'
```

Override it on a single page:

```yaml
---
title: "Guest Post"
author: "Jane Smith"
---
```

Or list multiple authors:

```yaml
---
title: "Article with Multiple Authors"
author:
  - Jane Smith
  - John Doe
---
```

The page-level `author` takes precedence over `[params.author].name`. Author
values are used in `<meta name="author">`, Open Graph and Twitter metadata,
Schema.org data, RSS, Atom, JSON Feed, and `humans.txt`. The article template
shows the post's date, not an author bio.

---

## Markdown and CommonMark

Content is written in Markdown and processed by Hugo's Goldmark renderer,
which follows CommonMark. You can read the full syntax in the
[CommonMark specification](https://spec.commonmark.org/).

### Basic formatting

Use standard Markdown for headings, paragraphs, lists, links, emphasis, and
inline code:

```markdown
## Section heading

This is a paragraph with **bold**, *italic*, `inline code`, and a
[link](https://gohugo.io/).

- First item
- Second item
- Third item

1. First step
2. Second step
```

Raw HTML inside Markdown is disabled by Hugo's default Goldmark renderer. To
add an intentional HTML fragment, use the `raw-html` shortcode:

```markdown
{{</* raw-html */>}}
<p><mark>highlighted text</mark>, <ins>inserted text</ins>, <del>deleted text</del>, <u>underlined text</u>, H<sub>2</sub>O, and x<sup>2</sup>.</p>
{{</* /raw-html */>}}
```

renders as:

{{< raw-html >}}
<p><mark>highlighted text</mark>, <ins>inserted text</ins>, <del>deleted text</del>, <u>underlined text</u>, H<sub>2</sub>O, and x<sup>2</sup>.</p>
{{< /raw-html >}}

Alternatively, set `markup.goldmark.renderer.unsafe = true` in `hugo.toml` to
allow inline HTML directly in Markdown. Only enable that setting when you trust
everyone who can edit the site content.

Abbreviations can use the `abbr` shortcode:

```markdown
{{</* abbr title="Structured Query Language" text="SQL" */>}}
```

For example, {{< abbr title="Structured Query Language" text="SQL" >}} is a
language for querying relational databases.

### Blockquotes

```markdown
> This is an example blockquote.
>
> It can span multiple paragraphs.
> Just keep using the `>` prefix.
```

renders as:

> This is an example blockquote.
>
> It can span multiple paragraphs.
> Just keep using the `>` prefix.

Add two trailing spaces at the end of a line for a hard line break inside a
paragraph or blockquote.

### Tables

Tables use the usual GFM pipe syntax. Alignment is controlled by colons in the
separator row:

```markdown
| Operation | Average case | Worst case |
| :--- | :---: | ---: |
| Hash table lookup | \(O(1)\) | \(O(n)\) |
| Quicksort | \(O(n \log n)\) | \(O(n^2)\) |
| Dynamic array append | \(O(1)\) | \(O(n)\) |
| Binary search | \(O(\log n)\) | \(O(\log n)\) |
```

renders as:

| Operation | Average case | Worst case |
| :--- | :---: | ---: |
| Hash table lookup | \(O(1)\) | \(O(n)\) |
| Quicksort | \(O(n \log n)\) | \(O(n^2)\) |
| Dynamic array append | \(O(1)\) | \(O(n)\) |
| Binary search | \(O(\log n)\) | \(O(\log n)\) |

Wide tables scroll or wrap according to the browser width. Keep cells short
when possible.

### Footnotes and citations

Hugo's built-in footnotes use standard Markdown syntax. Put several references in
one paragraph when you want the footnotes close together:

```markdown
Footnotes are rendered at the bottom of the page.[^note] A second footnote can be
short and sweet.[^short] A third includes `inline code`, **bold text**, *italic
text*, and inline LaTeX math \(a^2 + b^2 = c^2\).[^rich]

[^note]: This is the footnote text. Footnotes can span multiple lines by
    indenting continuation lines.
[^short]: Short and sweet.
[^rich]: A footnote with `inline code`, **bold text**, *italic text*, and
    inline math \(a^2 + b^2 = c^2\).
```

Footnotes are rendered at the bottom of the page.[^note] A second footnote can
be short and sweet.[^short] A third includes `inline code`, **bold text**,
*italic text*, and inline LaTeX math \(a^2 + b^2 = c^2\).[^rich]

[^note]: This is the footnote text. Footnotes can span multiple lines by
    indenting continuation lines.

[^short]: Short and sweet.

[^rich]: A footnote with `inline code`, **bold text**, *italic text*, and
    inline math \(a^2 + b^2 = c^2\).

*vedi* also provides shortcodes for custom, author-separated footnotes when you
need more than one footnote series:

```markdown
An inline custom marker{{</* footnote "fn-intro" */>}} appears here.

{{</* footnotesList */>}}
{{</* citation "fn-intro" "The custom footnote text." */>}}
{{</* /footnotesList */>}}
```

An inline custom marker{{< footnote "fn-intro" >}} appears here.

{{< footnotesList >}}
{{< citation "fn-intro" "The custom footnote text. Use the footnote shortcode for the marker and citation inside the footnotesList wrapper." >}}
{{< /footnotesList >}}

### Shortcodes

Shortcodes add reusable HTML to Markdown content. These shortcodes are included
with *vedi*:

| Shortcode | Parameters | Purpose |
| --- | --- | --- |
| `toc` | None | Insert the page table of contents. |
| `link` | `src`, `title`, `class`, `target`, `rel`, `hreflang` | Link with optional attributes. `src` is converted with `absURL`. |
| `img` | `src`, `alt`, `width`, `height`, `class`, `link` | Image tag with optional attributes. Set `link="true"` to wrap the image in a new-tab link to the full image. |
| `abbr` | `title`, `text` | Abbreviation with a tooltip. |
| `callout` | Type, optional `title` | Styled note, tip, important, warning, or caution block. |
| `raw-html` | Inner content | Output raw HTML without Markdown processing. |
| `year` | None | Output the current year. |
| `mini-toc` | None | Render the Latest posts list used on the home page. |
| `form-search` | None | Render the Lunr client-side search form and scripts. |
| `footnote` | Footnote identifier | Insert a custom footnote marker. |
| `citation` | Footnote identifier, text | Insert a custom footnote list item. |
| `footnotesList` | Inner content | Wrap custom footnote items. |

The current year is {{< year >}}.

Use `raw-html` when a page needs an intentional HTML block that Markdown should
not rewrite. Content inside it is not processed as Markdown and is not sanitized
by the theme, so only use it with trusted content.

### Callouts

Callouts highlight notes, tips, important details, warnings, and cautions. Use
the `callout` shortcode with one of the five types. Each type has a matching
title, icon, and color:

```markdown
{{</* callout note */>}}
Useful context that readers can safely skip.
{{</* /callout */>}}

{{</* callout tip */>}}
A shortcut that makes the next step easier.
{{</* /callout */>}}

{{</* callout important */>}}
Information readers need to know before continuing.
{{</* /callout */>}}

{{</* callout warning */>}}
Something that can go wrong if it is overlooked.
{{</* /callout */>}}

{{</* callout caution */>}}
A risk with serious consequences.
{{</* /callout */>}}
```

renders as:

{{< callout note >}}
Useful context that readers can safely skip.
{{< /callout >}}

{{< callout tip >}}
A shortcut that makes the next step easier.
{{< /callout >}}

{{< callout important >}}
Information readers need to know before continuing.
{{< /callout >}}

{{< callout warning >}}
Something that can go wrong if it is overlooked.
{{< /callout >}}

{{< callout caution >}}
A risk with serious consequences.
{{< /callout >}}

The default title can be replaced by passing a custom title after the type.
Titles are plain text:

```markdown
{{</* callout note "Heads up" */>}}
The styling stays the same while the title changes.
{{</* /callout */>}}
```

renders as:

{{< callout note "Heads up" >}}
The styling stays the same while the title changes.
{{< /callout >}}

Callouts can hold longer passages with several lines or paragraphs. Give the
reader enough context to understand why the aside matters:

```markdown
{{</* callout warning */>}}
A longer callout can hold several sentences. It wraps normally, keeps the left
border and title aligned, and gives the reader a visual break without turning
the passage into a heading or pulling it out of the flow.

Use separate paragraphs when the aside needs more room.
{{</* /callout */>}}
```

renders as:

{{< callout warning >}}
A longer callout can hold several sentences. It wraps normally, keeps the left
border and title aligned, and gives the reader a visual break without turning
the passage into a heading or pulling it out of the flow.

Use separate paragraphs when the aside needs more room.
{{< /callout >}}

The inner content is rendered as Markdown, so callouts can include emphasis,
inline code, lists, links, and fenced code blocks:

````markdown
{{</* callout important */>}}
Callouts render **bold**, *italic*, and `inline code` as Markdown. They can
also include lists and fenced code blocks:

```go
func main() {
    fmt.Println("hello from a callout")
}
```
{{</* /callout */>}}
````

renders as:

{{< callout important >}}
Callouts render **bold**, *italic*, and `inline code` as Markdown. They can
also include lists and fenced code blocks:

```go
func main() {
    fmt.Println("hello from a callout")
}
```
{{< /callout >}}

You can also use named parameters: `type="warning"` and `title="Heads up"`.
Hugo does not allow mixing positional and named parameters in the same
shortcode call. Unknown types fall back to `note` and produce a warning during
the build.

---

## Code and syntax highlighting

Hugo uses Chroma for syntax highlighting. Fenced code blocks with a language
identifier are highlighted automatically, and *vedi* provides matching light
and dark syntax colors. Inline code uses backticks.

### Basic fenced code

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello from vedi")
}
```

### Advanced highlighting options

Chroma supports line numbers, line highlighting, and custom starting line
numbers through code fence attributes:

````markdown
```go {linenos=table,hl_lines=[4,"8-9"],linenostart=1}
package main

import "fmt"

func main() {
    total := 0
    for i := 1; i <= 10; i++ {
        total += i
    }
    fmt.Println("sum:", total)
}
```
````

renders as:

```go {linenos=table,hl_lines=[4,"8-9"],linenostart=1}
package main

import "fmt"

func main() {
    total := 0
    for i := 1; i <= 10; i++ {
        total += i
    }
    fmt.Println("sum:", total)
}
```

The theme reads language identifiers from the fence. Most languages supported
by Chroma work without extra configuration.

### Programming languages

Only a few popular languages have examples here. Syntax highlighting is
provided by [Chroma](https://github.com/alecthomas/chroma), the highlighter
built into Hugo, so Chroma determines which languages are supported. Many more
languages work by using their fence identifier, including Lua, PHP, Ruby,
Scala, SQL, Haskell, and Elixir.

Where a language has a documentation comment convention, the examples use it
because API documentation tools consume these comments: `///` in Dart, Rust,
and Swift; `/** ... */` in Java, Kotlin, JavaScript, TypeScript, and
Objective-C; and Doxygen comments in C and C++. Go uses plain `//` doc comments
for `go doc`, and Bash uses `#`. Tools such as dartdoc, rustdoc, DocC, Javadoc,
KDoc, JSDoc, Doxygen, and `go doc` treat these comments as documentation rather
than ordinary code comments. Java 23 and newer also accept `///` Markdown doc
comments, but the example keeps the traditional Javadoc form for compatibility.

#### C

```c
#include <stdbool.h>

/**
 * Return true when the three sides form a right triangle.
 */
bool is_right_triangle(int a, int b, int c) {
    int x = a, y = b, z = c;
    /* Sort the sides so z is the hypotenuse. */
    if (x > y) { int t = x; x = y; y = t; }
    if (y > z) { int t = y; y = z; z = t; }
    if (x > y) { int t = x; x = y; y = t; }
    return x * x + y * y == z * z;
}
```

#### C++

```cpp
#include <algorithm>
#include <vector>

/// Return the second-largest value, or a default value for short inputs.
template <typename T>
T second_largest(std::vector<T> values) {
    if (values.size() < 2) return T{};
    std::sort(values.begin(), values.end());
    return values[values.size() - 2];
}
```

#### Rust

```rust
/// Check whether two words contain the same letters.
fn is_anagram(a: &str, b: &str) -> bool {
    // Sort the characters of both words before comparing them.
    let mut left: Vec<char> = a.chars().collect();
    let mut right: Vec<char> = b.chars().collect();
    left.sort_unstable();
    right.sort_unstable();
    left == right
}
```

#### Go

```go
package main

import (
    "fmt"
    "strings"
)

// wordCount counts how often each word appears in text.
func wordCount(text string) map[string]int {
    counts := make(map[string]int)
    for _, word := range strings.Fields(text) {
        // Normalize words so "Go" and "go" count together.
        counts[strings.ToLower(word)]++
    }
    return counts
}

func main() {
    fmt.Println(wordCount("go go gadget"))
}
```

#### Java

```java
/**
 * A factory that creates factories, because enterprise.
 */
public class AbstractFactoryFactory {
    public static void main(String[] args) {
        // TODO: delegate this to AbstractFactoryFactoryFactory.
        System.out.println("Hello from the AbstractFactoryFactory!");
    }
}
```

#### Kotlin

```kotlin
package com.example.greeting

import android.os.Bundle
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity

/**
 * A minimal Android activity that shows a greeting.
 */
class MainActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // Set the content view directly instead of inflating a layout file.
        setContentView(TextView(this).apply { text = "Hello, Android!" })
    }
}
```

#### JavaScript

```javascript
/**
 * Fetch a list of posts and parse the response as JSON.
 * @param {string} url - Feed or API endpoint to request.
 * @returns {Promise<unknown>} Parsed JSON response.
 */
async function loadPosts(url) {
  const response = await fetch(url);
  if (!response.ok) {
    // Throw so callers can handle a failed request.
    throw new Error(`Request failed: ${response.status}`);
  }
  return response.json();
}
```

#### TypeScript

```typescript
/** Shape of a post returned by the API. */
type Post = {
  title: string;
  tags: string[];
  published: boolean;
};

/**
 * Return the titles of published posts, preserving their order.
 */
function publishedTitles(posts: Post[]): string[] {
  return posts.filter((post) => post.published).map((post) => post.title);
}
```

#### Dart

```dart
import 'package:flutter/material.dart';

/// A simple Flutter widget that displays a greeting.
class Greeting extends StatelessWidget {
  const Greeting({super.key, required this.name});

  final String name;

  @override
  Widget build(BuildContext context) {
    // Center the greeting using the current theme's text style.
    return Center(
      child: Text(
        'Hello, $name!',
        style: Theme.of(context).textTheme.headlineMedium,
      ),
    );
  }
}
```

#### Swift

```swift
import SwiftUI

/// A simple SwiftUI screen with a greeting and a counter.
struct GreetingView: View {
    @State private var count = 0

    var body: some View {
        VStack(spacing: 16) {
            // Update the count when the button is tapped.
            Text("Tapped \(count) times")
            Button("Tap me") {
                count += 1
            }
        }
        .padding()
    }
}
```

#### Objective-C

```objc
#import <Foundation/Foundation.h>

/**
 * A simple greeter class that wraps a Foundation string.
 */
@interface Greeter : NSObject
- (NSString *)greet:(NSString *)name;
@end

@implementation Greeter
- (NSString *)greet:(NSString *)name {
    // Build a greeting using Foundation string formatting.
    return [NSString stringWithFormat:@"Hello, %@!", name];
}
@end
```

#### Bash

```bash
#!/usr/bin/env bash
set -euo pipefail

# Count the lines in each Markdown file in the current directory.
for file in *.md; do
  if [[ -f "$file" ]]; then
    printf '%s: %s lines\n' "$file" "$(wc -l < "$file")"
  fi
done
```

### Markup and data formats

#### YAML

```yaml
title: Example post
draft: false
tags:
  - hugo
  - yaml
```

#### TOML

```toml
baseURL = 'https://example.com/'
title = 'Example site'

[params]
  readmore = true
  recentPostsSize = 6
```

#### JSON

```json
{
  "version": "https://jsonfeed.org/version/1.1",
  "title": "Example feed",
  "items": []
}
```

#### HTML

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <title>Example page</title>
  </head>
  <body>
    <main>
      <h1>Hello, world</h1>
    </main>
  </body>
</html>
```

#### CSS

```css
:root {
  --color-link: #841212;
}

a {
  color: var(--color-link);
  text-decoration: none;
}
```

#### Markdown

```markdown
## Heading

A paragraph with a [link](https://gohugo.io/) and `code`.

- First item
- Second item
```

---

## Mathematics

*vedi* integrates [MathJax](https://www.mathjax.org/) for LaTeX math and loads
it only when a page needs it. Add `math: true` to the front matter of a page:

```yaml
---
title: My Page with Math
math: true
---
```

To load MathJax on every page instead, set the parameter in `hugo.toml`:

```toml
[params]
  math = true
```

Enabling it globally is only recommended if most pages use math, because
MathJax adds a network request and JavaScript work to each page. The theme's
MathJax configuration enables `mhchem` for chemical formulas.

### Inline math

Wrap inline math in `\(` and `\)`:

```latex
The field satisfies \(\nabla \cdot \mathbf{E} = \rho / \varepsilon_0\).
Bubble sort takes \(O(n^2)\) time in the worst case.
```

renders as:

The field satisfies \(\nabla \cdot \mathbf{E} = \rho / \varepsilon_0\).
Bubble sort takes \(O(n^2)\) time in the worst case.

### Display math

Use `\[` and `\]` for display math:

```latex
\[
\int_0^1 x^2 \, dx = \frac{1}{3}
\]
```

renders as:

\[
\int_0^1 x^2 \, dx = \frac{1}{3}
\]

Alternatively, wrap the expression in `$$`:

```latex
$$
\lim_{n \to \infty} \left(1 + \frac{1}{n}\right)^n = e
$$
```

renders as:

$$
\lim_{n \to \infty} \left(1 + \frac{1}{n}\right)^n = e
$$

### Aligned equations and matrices

Use `aligned`, `bmatrix`, and other standard LaTeX environments inside display
math:

```latex
\[
\begin{aligned}
\mathrm{NPV} &= \sum_{t=0}^{n} \frac{CF_t}{(1+r)^t} \\
A &= \begin{bmatrix}
a_{11} & a_{12} \\
a_{21} & a_{22}
\end{bmatrix}
\end{aligned}
\]
```

renders as:

\[
\begin{aligned}
\mathrm{NPV} &= \sum_{t=0}^{n} \frac{CF_t}{(1+r)^t} \\
A &= \begin{bmatrix}
a_{11} & a_{12} \\
a_{21} & a_{22}
\end{bmatrix}
\end{aligned}
\]

### Physics examples

Maxwell's equations in differential form:

```latex
\[
\begin{aligned}
\nabla \cdot \mathbf{E} &= \frac{\rho}{\varepsilon_0} \\
\nabla \cdot \mathbf{B} &= 0 \\
\nabla \times \mathbf{E} &= -\frac{\partial \mathbf{B}}{\partial t} \\
\nabla \times \mathbf{B} &= \mu_0 \mathbf{J} + \mu_0 \varepsilon_0 \frac{\partial \mathbf{E}}{\partial t}
\end{aligned}
\]
```

renders as:

\[
\begin{aligned}
\nabla \cdot \mathbf{E} &= \frac{\rho}{\varepsilon_0} \\
\nabla \cdot \mathbf{B} &= 0 \\
\nabla \times \mathbf{E} &= -\frac{\partial \mathbf{B}}{\partial t} \\
\nabla \times \mathbf{B} &= \mu_0 \mathbf{J} + \mu_0 \varepsilon_0 \frac{\partial \mathbf{E}}{\partial t}
\end{aligned}
\]

### Chemistry and `mhchem`

The `mhchem` extension included with *vedi* typesets chemical formulas and
reactions with `\ce{...}` and physical quantities with `\pu{...}`:

```latex
\[
\ce{2H2 + O2 -> 2H2O}
\]

\[
C_p[\ce{H2O(l)}] = \pu{75.3 J // mol K}
\]
```

renders as:

\[
\ce{2H2 + O2 -> 2H2O}
\]

\[
C_p[\ce{H2O(l)}] = \pu{75.3 J // mol K}
\]

Organic structural formulas also work with condensed notation:

```latex
\[
\ce{H2C=CH2}
\]
```

renders as:

\[
\ce{H2C=CH2}
\]

---

## Diagrams

### Mermaid

[Mermaid](https://mermaid.js.org/) renders diagrams from text definitions.
Add `mermaid: true` to a page's front matter and use a fenced code block with
the `mermaid` language tag. *vedi* loads Mermaid from a CDN only when the page
opts in and contains a diagram:

```yaml
---
title: My Page with Diagrams
mermaid: true
---
```

To load Mermaid on every page that contains a diagram instead, set the parameter
in `hugo.toml`:

```toml
[params]
  mermaid = true
```

Enabling it globally is only recommended if most pages use diagrams, because
Mermaid adds a network request and JavaScript work to each page with a diagram.
Without `mermaid: true`, the code block renders as plain text.

A basic flowchart:

````markdown
```mermaid
flowchart TD
    A[Write Markdown] --> B{Build with Hugo}
    B --> C[Static HTML]
    B --> D[Feeds and search index]
```
````

renders as:

```mermaid
flowchart TD
    A[Write Markdown] --> B{Build with Hugo}
    B --> C[Static HTML]
    B --> D[Feeds and search index]
```

A more advanced sequence diagram:

````markdown
```mermaid
sequenceDiagram
    participant Browser
    participant Server
    Browser->>Server: GET /documentation/
    Server-->>Browser: HTML, CSS, and scripts
    Browser->>Browser: Render page
```
````

renders as:

```mermaid
sequenceDiagram
    participant Browser
    participant Server
    Browser->>Server: GET /documentation/
    Server-->>Browser: HTML, CSS, and scripts
    Browser->>Browser: Render page
```

Mermaid diagrams keep a light background in dark mode for readability. Other
page content still follows the light or dark color scheme.

### GoAT ASCII diagrams

Hugo includes [GoAT](https://github.com/bep/goat) for rendering ASCII diagrams.
Add `goat` to a fenced code block and Hugo converts the text into a diagram.

Basic tree:

````text
        root
       /    \
    left    right
    /  \      |
  a     b     c
````

renders as:

```goat
        root
       /    \
    left    right
    /  \      |
  a     b     c
```

A more advanced box diagram:

````text
+---------+       +---------+       +---------+
| Client  | ----> | Server  | ----> | Storage |
+---------+       +---------+       +---------+
     ^                                     |
     |                                     v
     +------------- response -------------+
````

renders as:

```goat
+---------+       +---------+       +---------+
| Client  | ----> | Server  | ----> | Storage |
+---------+       +---------+       +---------+
     ^                                     |
     |                                     v
     +------------- response -------------+
```

---

## Tables of contents

*vedi* supports three table-of-contents patterns.

### Page table of contents

Place the `toc` shortcode near the top of a long page:

```markdown
{{</* toc */>}}
```

It inserts a Contents heading followed by Hugo's table of contents for that page.
This documentation page uses it at the top.

### Sidebar table of contents

Set `toc: true` in a page's front matter:

```yaml
---
title: Long Reference Page
toc: true
---
```

When `toc` is enabled, the normal sidebar is replaced by a sidebar containing the
page's headings and a Home link. This is useful for long reference documents.

### Latest posts on the home page

When `content/_index.md` has no body content, the home page lists the main
section pages with pagination. When `content/_index.md` does have body content,
the home page renders the introduction followed by the Latest posts list.
The list comes from `layouts/partials/mini-toc.html` and sorts pages by date:

```html
{{ $mainSections := site.Params.mainSections | default (slice "posts") }}
{{ $section := where site.RegularPages.ByDate.Reverse "Section" "in" $mainSections }}
{{ $maxPosts := site.Params.recentPostsSize | default 6 }}

{{ range (first $maxPosts $section) }}
  {{ partial "post-toc-summary" . }}
{{ end }}

{{ if gt (len $section) $maxPosts }}
  <a href="{{ (site.GetPage (printf "/%s" (index $mainSections 0))).RelPermalink }}">
    {{ i18n "all_posts" }}
  </a>
{{ end }}
```

Configure the number of entries with `recentPostsSize` in `hugo.toml`. When
there are more posts than the configured limit, the list adds an `All posts`
link to the first main section page. You can reuse the list on another page
with the `mini-toc` shortcode:

```markdown
{{</* mini-toc */>}}
```

To customize the home page list, override
`layouts/partials/mini-toc.html` in your project.

### Heading anchors

Headings rendered by *vedi* include a visible `#` anchor link on hover or focus.
The link points to the heading ID, so you can share direct links to sections.
Headings inside the `toc` shortcode and sidebar TOC are generated from the same
heading structure.

---

## Search

*vedi* includes client-side search powered by
[Lunr.js](https://lunrjs.com/). Search runs entirely in the browser, and the
search index is generated at `/index.json`.

### Add a search page

Create `content/search.md`:

```markdown
---
title: Search
---

{{</* form-search */>}}
```

Then add the page to `[menus.main]`:

```toml
[[menus.main]]
  identifier = 'search'
  name = 'Search'
  pageRef = '/search'
  weight = 7
```

The shortcode renders the search form, loads Lunr and the search script, and
renders results as you type.

### Configure search

```toml
[params.search]
  maxSummaryLength = 100
  languages = ['en', 'es']
```

- `maxSummaryLength` controls how much of each result snippet is shown.
- `languages` lists language stems to include. English is built in; other
  languages use the matching `lunr.<language>.js` file mounted by the theme
  module. Most sites only need `['en']`.

Pages in `mainSections` are indexed when they have content and are not drafts.
To exclude a page from search, set `searchable: false` or `private: true` in its
front matter.

### Search limitations

Search requires JavaScript. The search index includes page titles, tags, and
plain text content for pages in `mainSections`; it does not index drafts or
private pages.

---

## Tags and categories

### Tags

Add tags to a post:

```yaml
---
title: "A Post About HTTP"
tags:
  - http
  - networking
  - caching
---
```

*vedi* renders tag pills on each post and links them to `/tags/<tag>/`. The
`/tags/` page lists all tags with post counts. Tag pages paginate posts that
share the tag. The theme's example content also includes a `tags/_index.md`
page so the tag cloud has a title.

### Categories

Categories use the same taxonomy system when configured in `hugo.toml`:

```toml
[taxonomies]
  tag = 'tags'
  category = 'categories'
```

Add categories to a post:

```yaml
---
title: "A Tutorial"
categories:
  - Tutorials
---
```

Categories are shown above the tags on single post pages and link to
`/categories/<category>/`. Set the taxonomy only if you plan to use it; the
showcase primarily uses tags.

### Pagination

Section lists, tag pages, category pages, and term pages use Hugo pagination.
Set the page size in `hugo.toml`:

```toml
[pagination]
  pagerSize = 10
```

Pagination controls appear only when there is more than one page.

---

## Feeds

*vedi* outputs RSS 2.0, Atom, and JSON Feed for the home page, and RSS, Atom,
and JSON feeds for sections when enabled in `[outputs]`.

### Feed URLs

The showcase generates:

- `/rss.xml` for RSS 2.0
- `/atom.xml` for Atom
- `/feed.json` for JSON Feed
- Section feeds such as `/posts/rss.xml`, `/posts/atom.xml`, and `/posts/feed.json`

The exact feed links in the sidebar footer come from `[menus.feeds]`:

```toml
[[menus.feeds]]
  identifier = 'rss'
  name = 'RSS 2.0'
  url = '/rss.xml'
  weight = 1

[[menus.feeds]]
  identifier = 'atom'
  name = 'Atom'
  url = '/atom.xml'
  weight = 2

[[menus.feeds]]
  identifier = 'json'
  name = 'JSON Feed'
  url = '/feed.json'
  weight = 3
```

Feed discovery links are also added to the `<head>` automatically through
Hugo's alternative output formats.

### Feed configuration

```toml
[params]
  feedSize = 25

[outputs]
  home = ['html', 'rss', 'manifest', 'atom', 'jsonfeed', 'json', 'humanstxt']
  section = ['html', 'rss', 'atom', 'jsonfeed']
```

- `feedSize` limits the number of items in each feed.
- `copyright` and the site author populate feed metadata. The `{year}` placeholder in `copyright` is replaced with the current year.
- `mainSections` controls which posts appear in the home feed.
- Each post's `description` or summary is used for feed summaries.

### Disable feeds

To disable one feed, remove its output format from `[outputs]` and remove or
comment out the matching entry in `[menus.feeds]`. The feed file is no longer
built and the footer link disappears.

To disable all three feeds, remove `rss`, `atom`, and `jsonfeed` from the
relevant `[outputs]` lists and remove all `[[menus.feeds]]` entries. When no feed
menu entries remain, the theme omits the footer feed row.

The theme also renders a web app manifest when `manifest` is included in the
home outputs. Its template lives at `layouts/_default/home.manifest.webmanifest`.

---

## Theming and customization

### CSS variables

Colors, typography, and layout dimensions are defined as CSS variables in
`assets/css/style.css`. Core variables include:

```css
:root {
  --font-body: "Palatino Linotype", "Book Antiqua", Palatino, serif;
  --font-heading: sans-serif;
  --font-sidebar: "PT Sans", Helvetica, Arial, sans-serif;
  --font-code: Menlo, Monaco, "Courier New", monospace;
  --font-masthead: var(--font-body);
  --font-size-base: 1.25em;
  --color-bg: #fff;
  --color-bg-secondary: #f9f9f9;
  --color-text: #454545;
  --color-text-muted: #676767;
  --color-text-heading: #404040;
  --color-link: #841212;
  --color-link-sidebar: #841212;
  --color-border: #eee;
  --color-accent: #ac4142;
  --color-on-accent: #fff;
  --color-code-bg: #f7f7f7;
  --color-code-text: #1f2328;
}
```

Dark mode overrides these values for `@media (prefers-color-scheme: dark)` and
for an explicit `data-theme="dark"` selection. Token selectors use `:where()`
with zero specificity, so custom `:root` declarations in `custom-head.html`
continue to win in every theme. Component tokens cover callout blocks, code
blocks, forms, search highlights, the sidebar, masthead colors, and social link
hover colors, so a custom palette can override them without editing the
stylesheet.

### Theme selector

The sidebar footer includes a three-way System / Light / Dark selector by
default. System follows the operating system and clears any saved choice.
Light and Dark store `vedi-color-scheme` in the browser's `localStorage` and
override `prefers-color-scheme`. A small inline script in the head applies the
saved choice before the stylesheet loads, so a manual theme does not flash the
wrong colors on page load.

The selector stays hidden until JavaScript initializes it. Without JavaScript,
pages keep following the operating system and no dead control appears. The
script also updates `theme-color` metadata for the active theme.

To hide the selector, set `showColorSchemeToggle = false` under `[params]`:

```toml
[params]
  showColorSchemeToggle = false
```

With the selector disabled, the theme renders no selector and no early theme
script, and appearance follows the operating system as before.

### Add custom styles

Create `layouts/partials/custom-head.html` in your project and add a style
block. This is the recommended way to try a custom palette without editing the
theme:

```html
<style>
  :root {
    --color-link: #1d4ed8;
    --color-link-sidebar: #1d4ed8;
    --color-accent: #1d4ed8;
  }

  @media (prefers-color-scheme: dark) {
    :root {
      --color-link: #93c5fd;
      --color-link-sidebar: #93c5fd;
      --color-accent: #93c5fd;
    }
  }
</style>
```

You can also change `--font-body`, `--font-heading`, `--font-sidebar`,
`--font-code`, and `--font-masthead`. For deeper changes,
override `assets/css/style.css` in your project or adjust the Chroma colors in
`assets/css/syntax.css`.

### Syntax highlighting colors

`assets/css/syntax.css` combines a light GitHub theme with a dark GitHub theme.
The dark rules apply under `@media (prefers-color-scheme: dark)` when Light has
not been selected, and under an explicit `data-theme="dark"` override. Legacy
`colorScheme` configuration from Ed is not used by *vedi*; theme colors are
controlled by CSS variables and stylesheets.

To use different Chroma colors, generate a light and a dark stylesheet with
`hugo gen chromastyles --style=<theme-name>` and replace the rules in
`assets/css/syntax.css`. Keep the light rules as generated. Scope the dark
rules with `:where(:root:not([data-theme="light"]))` inside the
`prefers-color-scheme` query, and repeat them with
`:where(:root[data-theme="dark"])` for an explicit Dark selection. For
example, generate the light half with:

```bash
hugo gen chromastyles --style=github > /tmp/syntax-light.css
```

### Override templates and assets

Any file in the theme's `layouts/` directory can be overridden by creating a file
with the same path in your project's `layouts/` directory. For example, copy
`layouts/partials/footer.html` from the theme into your project to change the
sidebar footer without forking the whole theme.

The empty `custom-head.html` and `custom-scripts.html` partials are intended for
small additions. For larger changes, override templates directly.

### Sidebar behavior

The sidebar is a CSS-only drawer controlled by a hidden checkbox. JavaScript
adds keyboard support, closes the sidebar when clicking outside it or pressing
Escape, and enables touch swipe gestures from the left edge. For print styles,
the sidebar toggle is hidden.

---

## JavaScript and no-JavaScript behavior

The site is intended to remain fully functional without JavaScript. Pages,
links, styles, code highlighting, and feeds work with scripts disabled. Features
that are JavaScript by nature, such as client-side search, MathJax rendering,
and Mermaid diagrams, are optional enhancements on top of the readable HTML.

The theme selector is a progressive enhancement. Its segmented control and
saved preference rely on JavaScript, so the control is hidden when scripts are
disabled. Without JavaScript, pages always follow the operating system color
scheme through CSS.

The sidebar is the one current exception: its keyboard and touch behavior relies
on JavaScript, and a no-JavaScript-compatible sidebar will be fixed soon.

---

## Getting help

The [Known Issues]({{< relref "/known-issues" >}}) page lists current limitations
and unfinished work. For general Hugo questions, use the
[Hugo forum](https://discourse.gohugo.io/) and read the
[Hugo documentation](https://gohugo.io/documentation/). The
[Credits]({{< relref "/credits" >}}) page lists the people and projects behind
*vedi* and its upstream themes.

Happy writing.
