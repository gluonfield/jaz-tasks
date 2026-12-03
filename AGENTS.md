# Engineering Rules

- Use Go 1.26.
- Use `github.com/lithammer/shortuuid/v4` for new product IDs, with its default alphabet. IDs retain all 128 UUID bits; never truncate them or invent another alphabet. Treat IDs as opaque, case-sensitive strings. Keep provider-owned IDs in their provider's format.
- Store product IDs and references as text. Preserve existing ID strings and links; generate shortuuids only for new records. Security tokens still use cryptographically secure token generation.
- Write self-documenting code. Add comments only to explain non-obvious behavior, constraints or reasons the code cannot express; omit comments that narrate the code.
- Keep implementations and JSON minimal; every line and field must earn its place. Prefer correcting contracts and deleting duplication over adding branches or layers.
- Publish strict Antigravity/Google-compatible MCP tool inputs: use one concrete type per schema node, declare array items, and express optional fields through the containing object's required list instead of nullable type unions. Keep documented clearing operations explicit and verify the registered tools/list schemas and tools/call behaviour.
- Write one statement per line; never join statements with semicolons.
- Trim strings at real input boundaries only: user input, config files, env vars, HTTP payloads, CLI args, and persisted loose text. Do not sprinkle `strings.TrimSpace` over internal constants, typed IDs, enum values, or values that have already crossed a validation boundary.
- When there's an opportunity for dramatic simplification or restructuring, bring it up. Favor moves that delete layers, unify shapes, collapse special cases, or make the design inevitable over incremental patches.
- Bug fixes should first look for deletion or correction of the underlying contract. A solution that only adds branches, flags, helpers, or UI glue is suspicious.
- Keep concrete implementations focused and interfaces small.
- Put behavior in the layer that owns the concept.
- Split files when a feature starts mixing transport, persistence, formatting, and UI concerns. Avoid pushing files toward 1k lines without a strong structural reason.
- Keep feature diffs scoped. Do not mix unrelated UI polish, dependency churn, or generated output into behavioral changes.
- Keep `main.go` files as command dispatch and process entrypoints only. Domain types, helpers, clients and request/response shapes belong in the package that owns that concept.
- Use Fx constructors directly in `fx.Provide`; avoid pass-through wrappers.
- Do not add defensive nil checks for required constructor-injected dependencies. If a required Fx service is missing, fail fast; model truly optional dependencies explicitly.
- Never commit secrets. Configuration comes from flags and env vars; document them in `.env.example`.
- Target deployments run the server on a VM and clients on user computers; never assume client-local file paths are visible to the server.
- Before handing off a completed feature or fix, run a code-review pass.
- Every test you add must be useful: it must run in the relevant verification path and either protect real behavior or clarify a tricky contract. Tests that need Postgres fail (not skip) when it is unavailable.

## Jaz design language

Linear is the reference and Jaz Tasks its in-house model; CRM and future products match both.

- Calm, dense work surfaces. Records set the hierarchy; no filler copy, explanatory paragraphs or decorative UI.
- Colour comes only from the tokens in `frontend/src/styles.css` (see `frontend/THEMING.md`): `bg` content, `panel` chrome, `raised` menus and dialogs, `ink`/`ink-2`/`ink-3` text, `border` hairlines, `primary` for selection and primary actions with white labels. Support light, dark and MCP host themes.
- Inter 13px for UI, 12px for secondary text, medium-weight headings, tabular figures for counts. Icons are 16px in `ink-2`.
- `--radius-control` (6px) for controls and rows, `--radius-card` (10px) for cards, menus and popovers. Separate surfaces by fill, not outlines; only floating layers get shadows.
- Actions use `Button` from `@jaz/ui/button`, the source package in Jaz Tasks `ui/`. Both products pin the same Git commit. Choose `variant` and `size`; callers add layout only. Keep form submission explicit with `type="submit"`; update the shared source instead of copying styles or adding another Button.
- Tasks' 232px sidebar, slim page headers, aligned table rows and short board cards. Create and edit in dialogs or contextual controls.
- Menus share `components/ui/menu.tsx`, `context-menu.tsx` and `dropdown-menu.tsx`, kept identical in every product: 32px rows of icon and label, `ink-3` shortcut hints where a shortcut exists, a filled ▸ on submenus, edge-to-edge separators. Group properties, then actions, then delete; delete stays neutral and confirms. Property submenus use `ContextMenuOptions`: a filter field, a check on the current value and number keys 1–9.
- Right-click menus repeat visible controls, never replace them. Hover and selection fills stay subtle; focus stays visible.
- Motion is 100–160ms on named properties, interruptible, and off under reduced motion. No bounce or load choreography.
- Inline MCP results fit their content; full app views keep navigation and record links.
- Verify UI in the real screen with realistic data, both themes and a narrow width, against Tasks and Linear.

## Linear compatibility

- `/graphql` implements a subset of Linear's public schema (`packages/sdk/src/schema.graphql` in `linear/linear`). Type, field, argument and input names, nullability and error messages must match Linear. Anything absent from `schema.graphqls` is unsupported and must fail validation rather than being silently ignored or approximated.
- Do not bend the schema to accommodate a client bug; if a client sends a document Linear rejects, reject it too (see `TestLinearCLIOperationsLinearRejects`).
- Unknown values stay unknown: a nullable field we do not track (e.g. `User.lastSeen`) returns null, never a guess.
- `internal/httpapi/gql/testdata/linear-cli` holds the exact documents `gluonfield/linear-cli` sends. Keep them passing; add a fixture whenever a new client operation is supported.

## Backend architecture

- Imports point one way: `server` -> `httpapi/<feature>` -> `internal/<feature>` -> `storage` contracts. Feature packages must not import `server`, `httpapi`, or `storage/postgres`; the Postgres adapter must not import feature packages.
- `internal/server` is the HTTP process shell: routing, auth, CORS, health and the web app. Feature behavior does not live there.
- `internal/tracker` owns issue-tracking semantics: filters, validation, lifecycle timestamps, history, pagination. A `tracker.Scope` is one actor's request-scoped view that memoizes the small catalog entities (users, teams, states, labels, projects, cycles); create one per request or tool call.
- Transports (`httpapi/gql`, the MCP endpoint, future adapters) translate protocol shapes only. GraphQL types bind directly to `storage` records and `tracker` inputs/filters through `gqlgen.yml`; add resolver code only for derived or related fields.
- Services take the actor explicitly (via `Scope`); services never read HTTP headers.
- Keep multi-record writes atomic in storage methods. `UpdateIssue` locks the row and runs the service's mutation inside the transaction.

## Authentication

- `internal/auth` owns identity. People sign in with OIDC and hold a server-side session cookie; agents and apps get OAuth 2.1 tokens from our own authorization server; personal API keys are a secondary path for scripts. All three resolve to the same `auth.Actor`.
- Tokens, keys, codes and session ids are opaque random values; store only their SHA-256. Never log them.
- `PUBLIC_URL` is the single source for the OIDC redirect URI, the OAuth issuer, metadata URLs and the cookie domain. Do not add parallel settings.
- Every 401 from a protected resource carries `WWW-Authenticate: Bearer resource_metadata=...`. Keep `/mcp` on the go-sdk bearer middleware.
- Settings endpoints that mint or revoke credentials require a browser session, never a bearer token.
- Development login is only for a loopback `PUBLIC_URL` without OIDC; keep it impossible to enable elsewhere. The demo workspace is seeded only in that mode.
- `internal/workspaces` owns membership: a person (OIDC identity) has one user row per workspace; new people get their own workspace; invites are the only way into another. A session or token acts as exactly one user row, so as exactly one workspace. Switching workspace re-points the session or OAuth grant at the person's user in the other workspace; an API key stays in its own.
- Tenant isolation is a hard requirement. Every storage query touching workspace data filters by `workspace_id` or reaches it through an already-scoped record. Extend `TestTenantIsolationGraphQL` and `TestTenantIsolationMCP` whenever you add a query, mutation or tool that takes a reference.

## Postgres and sqlc

- Migrations live in `backend/internal/storage/postgres/migrations` (goose, embedded, run at startup). Never edit a migration that has shipped; add a new one.
- Query SQL lives in `backend/internal/storage/postgres/queries/<feature>`; sqlc output goes to `backend/internal/storage/postgres/generated/<feature>` and is checked in. Handwritten `storage/postgres/*.go` files may open the pool, run migrations, manage transactions and map rows, but must not contain query SQL.
- `storage` records and inputs mirror the sqlc models and params field for field, so the adapter converts with a type conversion. A schema change fails to compile until the record follows; keep it that way instead of writing field-by-field mappers.
- Regenerate with `sqlc generate` (backend) and `go tool gqlgen generate` (in `internal/httpapi/gql`).

## Testing

- Test at the lowest boundary that protects behavior. Tracker tests run against a throwaway Postgres database (`postgrestest.New`) seeded with the demo workspace; GraphQL tests drive the real HTTP handler.
- Verification before every push: `go build ./... && go vet ./... && go test ./...` in `backend`, and `bun run check` (typecheck, lint, build) in `frontend`.

## Frontend

- The web app reads and writes tracker data only through `/graphql`. The session-only account endpoints under `/auth` (sign-in, API keys, authorized apps) are the one exception; they accept only JSON. Invites, renames and workspace switching go through GraphQL so they also work inside Jaz.
- The MCP App build (`bun run build`) embeds the same routes into `backend/internal/httpapi/mcpapi/app/mcp-app.html`; commit it with the frontend change that produced it. In MCP mode data flows through the `graphql` tool and `localStorage` may throw, so use `lib/storage`.
- Every color, radius, font and shadow comes from CSS custom properties that use Jaz's token names (`--color-bg`, `--color-ink`, `--radius-control`, ...) so the Jaz host can theme the app. See `frontend/THEMING.md`; never hardcode a color in a component.
- Shared hooks and lib code must not import component-owned types. Put cross-layer contracts in `lib`.
- Keep interactions keyboard-first.
