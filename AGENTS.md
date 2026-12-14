# Engineering conventions

Build the extension with `cd ui && npm ci && npm run build && npm test`. Use strict TypeScript and the React runtime exposed by Argo CD. Render resource fields through an explicit allowlist. Keep API calls same-origin and respect the configured base path. Test registration after every bundle change. Require a disposable cluster installation, isolation tests and offline startup evidence before declaring a release supported.
