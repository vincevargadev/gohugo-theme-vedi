---
title: "vedi"
---

# Hello World!

*vedi* is a lightweight, modern Hugo theme for software developers who write
personal blogs and technical notes. It is responsive and polished out of the
box, while staying clean, minimal, and easy to customize without a pile of
configuration.

The theme is built around developer content. It renders inline and fenced code
blocks with syntax highlighting, supports inline and display LaTeX math through
MathJax, and works with both Mermaid diagrams and GoAT ASCII diagrams. You also
get built-in client-side search, automatic light and dark appearance, tags, and
RSS, Atom, and JSON feeds.

Under the hood it stays intentionally small: plain CSS, a little vanilla
JavaScript, no frontend framework, and small asset bundles that load quickly.

*vedi* is built on {{< link src="https://gohugo.io/" class="external" target="_blank" rel="noopener noreferrer" >}}Hugo{{< /link >}},
an open-source static site generator written in Go. Hugo describes itself as
“the world’s fastest framework for building websites”: it turns Markdown
content into a complete static site in seconds, with no database or
server-side runtime required. It is widely used for personal blogs,
portfolios, documentation, corporate sites, and news sites, and has a large,
active community.

*vedi* is a fork of the brilliant {{< link src="https://github.com/sergeyklay/gohugo-theme-ed" class="external" target="_blank" rel="noopener noreferrer" >}}Ed theme{{< /link >}}.

To see *vedi* in action, visit {{< link src="https://vincevarga.dev/" class="external" target="_blank" rel="noopener noreferrer" >}}my personal blog{{< /link >}}.
Installation and configuration instructions are in the
[documentation]({{< relref "/documentation" >}}).

## Features

- Responsive layout with a fixed masthead and sidebar navigation
- Automatic light and dark appearance that follows the operating system
- Syntax highlighting with separate light and dark Chroma styles
- Inline and display LaTeX math through MathJax, including `mhchem` chemistry
- Mermaid diagrams and GoAT ASCII diagrams
- Built-in client-side search powered by Lunr
- Tags, categories, tag pages, and pagination
- Automatic table of contents in the sidebar or as a shortcode
- Heading anchor links for sharing sections
- Footnotes with backlinks and custom footnote and citation shortcodes
- RSS 2.0, Atom, and JSON Feed output
- Open Graph, Twitter Card, and Schema.org metadata
- Environment-aware `robots.txt`
- Lightweight frontend using plain CSS and vanilla JavaScript, with no
  frontend framework or Sass build step
- Custom head and script partials for small additions
- Open source under the MIT license
