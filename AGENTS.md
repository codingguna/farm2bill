---
summary: Farm2Bill workspace rules — version bumping on every update/release.
---

# Farm2Bill Workspace Rules

## Version Bumping on Every Update
Whenever building a new release or update (or running `build.bat` / `installer.iss`), always increment the app version in **all** versioned places before compiling:

1. **Installer Version & Filename** (`installer.iss`):
   - Increment `#define MyAppVersion "<major>.<minor>.<patch>"` (e.g. `1.1.0` → `1.1.1`).
   - Update `OutputBaseFilename=Farm2Bill_Setup_v<major>.<minor>.<patch>` to match `MyAppVersion`.
2. **Service Worker Cache** (`web/static/sw.js`):
   - Increment `CACHE_NAME` (e.g. `'farm2bill-v17'` → `'farm2bill-v18'`) whenever any file under `web/static/` changes.
3. **Stylesheet Cache-Busters** (`web/static/index.html`):
   - Increment `?v=<n>` on `css/style.css?v=...` and `css/print.css?v=...` whenever CSS changes.
4. **Build Script Output** (`build.bat`):
   - Keep all previous versioned installers (`Farm2Bill_Setup_v*.exe`) in `output\`; do not delete older versions.
