# Umapp

Umapp is a native menu bar app, and an iPhone app, that shows the websites of an Umami account and their visitors, with a server of its own on Cloudflare Workers. Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing code.

## Principles

- Keep each app under `apps/`. Run Go and NSGo commands in `apps/umapp`.
- Install the server's packages and run its scripts at the root, which holds the Bun workspaces; `apps/website` uses Bun on its own, outside them.
- `apps/umapp/go.mod` pins a released NSGo version; update it with `go get github.com/nsgo-dev/nsgo@vX.Y.Z` and `go mod tidy`, and change NSGo itself in its own repository.
- Keep documentation at the repository root, and README translations under `docs/readme/`.
- Use NSGo's `ui` components and its default theme; build reusable UI in NSGo rather than here.
- Pad every side of a bar, page or row alike: `gutter` for bars and pages, `inset` for rows.
- Keep the server's API in Umami's form for what the app reads, so the app talks to Umami and the server alike.
- Run Umami requests off the UI thread. Apply results on the main thread and never start that work inside a builder.
- Target macOS on Apple silicon (`macos_arm64`), iOS (`ios`) and the web (`web`, deployed to Cloudflare Workers); test iOS on the iPhone 18 Pro simulator.
- Keep the API key in the macOS keychain; on iOS it stays in the app's sandboxed config file, and on the web in the site's local storage.

## Working with the user

- Never create sub-Agents or Git worktrees; work directly in the current checkout.
- Do not commit, tag, push or publish without explicit authorization.

## Verification

Build and test each app from its directory, following [Development](README.md#development). A green headless run does not prove native behavior: review UI changes in a desktop session.

## Documentation

- Update a document only when a fact its reader needs changes.
- Avoid secondary labels and descriptions that restate a heading or value; let the layout explain.
- Write only what code and comments cannot show: purpose, boundaries and reasons.
- Keep each document within its budget and written for its reader; check its size after editing it.
- Record completed user-visible outcomes as one-sentence bullets (≤120 characters) with references such as `(#12 by @alice)` in a fragment under [changelog.d/](changelog.d/README.md), never directly in `CHANGELOG.md`; merge related work into one fragment.
- At release, rewrite `CHANGELOG.md` from the fragments as one release section and delete them.
- Track planned work in GitHub Issues, not roadmap files.
- Repair a document you touch instead of appending to it.
- Keep `README.md` and `docs/readme/README.zh-CN.md` equivalent; everything else, including code comments, is English.
- Keep documentation on the code branch and reconcile it during merges.
