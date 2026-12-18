# Changelog fragments

Each pull request with a user-visible change adds a kebab-case Markdown file here, such as `show-tags-on-iphone.md`, instead of editing `CHANGELOG.md`. A release rewrites `CHANGELOG.md` from the fragments and deletes them.

```markdown
### Fixed

- Keep the panel's range after the window closes. (#12 by @alice)
```

- Use only `###` headings of Keep a Changelog: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`.
- Write one sentence per bullet, at most 120 characters before its references, about what a user notices.
- Credit each pull request's author, as `(#12 by @alice)`.
