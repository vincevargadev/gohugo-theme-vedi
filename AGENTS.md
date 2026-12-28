# Commit message conventions

Follow these rules for every commit in this repository.

- First line: a short summary of the change focused on the user-perceivable impact. Keep it under 60 characters.
- Do not use conventional commit prefixes such as `feat:`, `fix:`, or `chore:`.
- Add a body after a blank line only when needed. Explain briefly why the change was necessary and why this approach was chosen; point out gotchas to the point without writing an essay.
- Write for developers with a couple of years of experience in plain, human-readable language. Focus on the end result from the end user's perspective. For developer ergonomics fixes, the developer is the end user.
- Do not list the files that were changed.
- Use code or technical terms only when they help clarity (for example a specific CSS property or an argument format), and explain them in plain language.

# Local toolchain

- Use the latest Hugo (`hugo`, currently 0.173.2 via Homebrew). The theme requires Hugo 0.173.2+ and Go 1.27.5+ for Hugo modules.
- Styles are plain CSS: `assets/css/style.css` is bundled with the generated Chroma syntax styles in `assets/css/syntax.css`. No Sass compiler is needed; add normal CSS instead of SCSS.

# Example site deploy

- Deploy the showcase at `vedi.vincevarga.dev` with `./release.sh` from the repository root.
- The script needs `DEPLOY_SSH_KEY` and `DEPLOY_SSH_HOST` in the environment or in an untracked `.release.env` file. Never commit server addresses, SSH key paths, or other deployment secrets.
- The script requires a clean `main` branch synced with `origin/main`, builds `exampleSite` against this checkout, backs up the previous server deployment, updates the Caddy snippet, reloads Caddy, and records a GitHub release for the deployed commit.
