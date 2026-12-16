# AGENTS.md

Domain vocabulary lives in `GLOSSARY.md`; decision rationale lives in `docs/adr/`. Read them only when a task needs established terminology or the reason behind a past decision. Check each ADR's status before treating it as current — some are superseded.

Everything mechanically checkable is enforced by CI (`go vet`, `go test`, `npm run typecheck`, `npm test`, `node scripts/check-conventions.mjs`, or `./scripts/check.ps1`). Do not restate those checks here or in skills.

**Browser Support:** Target evergreen Windows WebView2 and modern desktop browsers. Allow Baseline Newly Available features (Popover API, `<dialog>`, CSS Anchor Positioning, Container Queries, `@starting-style`, View Transitions, `content-visibility: auto`, `scrollbar-color`/`scrollbar-width`); for critical interactions, add only lightweight native feature-detection fallbacks (<= 20 lines) and zero external polyfill dependencies.
