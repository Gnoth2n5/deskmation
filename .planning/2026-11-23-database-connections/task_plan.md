# Shared database connections

## Goal
Add an application page for reusable PostgreSQL, MySQL, and SQLite connections. Use a compact database selection and connection form. Test connections before or after saving. Nodes select saved connections. Preserve legacy inline configurations and offer explicit conversion.

### Phase 1: Inspect storage, nodes, and navigation
Status: complete

### Phase 2: Shared connection service and tests
Status: complete

### Phase 3: Connection page, wizard, and node selection
Status: complete

### Phase 4: Regression tests and browser checks
Status: complete

### Phase 5: Formatting, catalogs, bindings, and build
Status: complete

## Next Step
Share the completed database connection page and verification results.

## Errors
- Some initial file names did not exist. Located the dashboard and credential files with rg.
- Browser labels included required markers. Used accessible label patterns.
- A node editor and its connection modal both have a dialog role. Scoped the browser check to the connection dialog name.
- Wails changed runtime file modes during binding generation. Restored the original file modes.
