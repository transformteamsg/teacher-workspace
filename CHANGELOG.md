# Changelog

All notable changes to this project will be documented in this file.

## 0.0.9 (2026-12-30)

Closes several security findings: signed-in sessions now end 30 days after sign-in however active they are, every state-changing request (sign-in and sign-out included) needs a valid CSRF token, and every response carries `Strict-Transport-Security`, `X-Frame-Options` and `Referrer-Policy`. The page now gives remote apps the teacher's Edupass role code and attributes, and the host can send App Shelf views and Help clicks to PostHog, which stays off unless configured.

`TW_SESSION_AUTHENTICATED_TTL` is renamed `TW_SESSION_AUTHENTICATED_IDLE_TTL`, and the old name is silently ignored: rename it in each deployed environment that sets it before deploying this version. Sessions signed in before the upgrade are discarded, so teachers have to sign in again ([#358](https://github.com/transformteamsg/teacher-workspace/pull/358)). `Strict-Transport-Security` covers subdomains and lasts a year in each browser, so confirm that nothing under a Teacher Workspace hostname needs plain HTTP before deploying this version ([#375](https://github.com/transformteamsg/teacher-workspace/pull/375)).

Remote apps now get a 403 with the code `invalid_csrf_token`, not a 401, for a state-changing `/api/` request from an ended session, and should reload the page when they see it ([#367](https://github.com/transformteamsg/teacher-workspace/pull/367)).

Versions stay in the `0.0.x` series while the host shell is pre-release, so this is a patch bump despite the feature below.

### Features ✨

- feat(`mock-edupass`): add a `staff-21` account at a school with a known name ([#347](https://github.com/transformteamsg/teacher-workspace/pull/347)) ([e1fa8a5](https://github.com/transformteamsg/teacher-workspace/commit/e1fa8a5))

### Bug Fixes 🐛

- fix(`server`): send `Strict-Transport-Security`, `X-Frame-Options` and `Referrer-Policy` on every response ([#375](https://github.com/transformteamsg/teacher-workspace/pull/375)) ([c1754bd](https://github.com/transformteamsg/teacher-workspace/commit/c1754bd))
- fix(`server/handler`): start the Edupass login with a form `POST` that carries a CSRF token ([#368](https://github.com/transformteamsg/teacher-workspace/pull/368)) ([11c8552](https://github.com/transformteamsg/teacher-workspace/commit/11c8552))
- fix(`server`): check a CSRF token on every state-changing request, including sign-out ([#367](https://github.com/transformteamsg/teacher-workspace/pull/367)) ([48b888b](https://github.com/transformteamsg/teacher-workspace/commit/48b888b))
- fix(`server`): end signed-in sessions after an absolute lifetime ([#358](https://github.com/transformteamsg/teacher-workspace/pull/358)) ([d6ec65b](https://github.com/transformteamsg/teacher-workspace/commit/d6ec65b))

### Chores 🧹

- chore(`mise.toml`): allow the `pnpm` install script so its native binary is used ([#379](https://github.com/transformteamsg/teacher-workspace/pull/379)) ([522327a](https://github.com/transformteamsg/teacher-workspace/commit/522327a))
- chore(`toolchain`): bump `node` from `24.22.1` to `26.15.1` ([#377](https://github.com/transformteamsg/teacher-workspace/pull/377)) ([bc41297](https://github.com/transformteamsg/teacher-workspace/commit/bc41297))
- chore(`toolchain`): bump `pnpm` from `11.22.0` to `12.31.0` ([#376](https://github.com/transformteamsg/teacher-workspace/pull/376)) ([6bf1239](https://github.com/transformteamsg/teacher-workspace/commit/6bf1239))
- chore(`host`): add PostHog tracking for App Shelf views and Help clicks ([#357](https://github.com/transformteamsg/teacher-workspace/pull/357)) ([cac0337](https://github.com/transformteamsg/teacher-workspace/commit/cac0337))
- chore(`server/handler`): expose the Edupass role code and attributes in the preloaded state ([#344](https://github.com/transformteamsg/teacher-workspace/pull/344)) ([49d5266](https://github.com/transformteamsg/teacher-workspace/commit/49d5266))

## 0.0.8 (2026-11-23)

Offers each remote app only to the schools its allowlist allows: the host shows a teacher only the apps their school is allowed, and the server refuses and logs proxied requests from schools that are not. The profile menu now shows the teacher's school name, and the login page reloads when the browser restores it from the back/forward cache.

Each registered remote app now needs an allowlist: set `TW_REMOTE_POSTS_ALLOWED_SCHOOL_CODES`, `TW_REMOTE_GROUPS_ALLOWED_SCHOOL_CODES`, `TW_REMOTE_MEETINGS_ALLOWED_SCHOOL_CODES` and `TW_REMOTE_STUDENTS_ALLOWED_SCHOOL_CODES` in each deployed environment before deploying this version. An unset allowlist allows no school, so the app disappears for every teacher, and `*` allows every school ([#333](https://github.com/transformteamsg/teacher-workspace/pull/333)).

Versions stay in the `0.0.x` series while the host shell is pre-release, so this is a patch bump despite the features below.

### Features ✨

- feat(`apps/host`): show remote apps only when the server allows them ([#338](https://github.com/transformteamsg/teacher-workspace/pull/338)) ([34929a2](https://github.com/transformteamsg/teacher-workspace/commit/34929a2))
- feat(`server/internal/handler`): refuse and log proxied requests from schools not allowed ([#335](https://github.com/transformteamsg/teacher-workspace/pull/335)) ([4e33a1b](https://github.com/transformteamsg/teacher-workspace/commit/4e33a1b))
- feat(`server/internal/handler`): offer only the apps the session's school is allowed ([#334](https://github.com/transformteamsg/teacher-workspace/pull/334)) ([fd5b278](https://github.com/transformteamsg/teacher-workspace/commit/fd5b278))
- feat(`server/internal/config`): add per-app allowed school code settings ([#333](https://github.com/transformteamsg/teacher-workspace/pull/333)) ([d0279b4](https://github.com/transformteamsg/teacher-workspace/commit/d0279b4))
- feat: show the teacher's school name in the profile menu ([#337](https://github.com/transformteamsg/teacher-workspace/pull/337)) ([a91bbb0](https://github.com/transformteamsg/teacher-workspace/commit/a91bbb0))

### Bug Fixes 🐛

- fix(`LoginView`): reload the login page when the browser restores it from the back/forward cache ([#331](https://github.com/transformteamsg/teacher-workspace/pull/331)) ([e2fcf54](https://github.com/transformteamsg/teacher-workspace/commit/e2fcf54))
- fix(`ci.yml`): check formatting instead of rewriting files in the format job ([#329](https://github.com/transformteamsg/teacher-workspace/pull/329)) ([da78fb9](https://github.com/transformteamsg/teacher-workspace/commit/da78fb9))

### Chores 🧹

- chore(`App.css`): import the prefixed `tw-animate-css` build and declare `--docked-drawer-shift` on `:root` ([#343](https://github.com/transformteamsg/teacher-workspace/pull/343)) ([c2baf94](https://github.com/transformteamsg/teacher-workspace/commit/c2baf94))
- chore(`.vscode`): open `src` CSS files in Tailwind CSS mode ([#330](https://github.com/transformteamsg/teacher-workspace/pull/330)) ([2fb4985](https://github.com/transformteamsg/teacher-workspace/commit/2fb4985))

## 0.0.7 (2026-11-16)

Ends the teacher's Edupass session on sign-out, rejects state-changing `/api/` requests that are cross-origin or carry no valid CSRF token, times out requests to remote app backends, and answers a handler panic with a 500. Groups becomes its own remote app, though release images now hide Posts and Student groups until Parents Gateway launches. The TW JWT's `attributes` claim now keeps only the Edupass attributes granted at the teacher's base role location.

Two settings are now required: set `TW_EDUPASS_END_SESSION_URL` and `TW_EDUPASS_POST_LOGOUT_REDIRECT_URL` in each deployed environment before deploying this version, and register the second with Edupass as a redirect URI ([#292](https://github.com/transformteamsg/teacher-workspace/pull/292)). The session cookie's name gains a `__Host-` prefix when `TW_SESSION_SECURE` is `true`, so teachers signed in before the upgrade have to sign in again ([#283](https://github.com/transformteamsg/teacher-workspace/pull/283)), and remote apps must send the session's CSRF token in `X-CSRF-Token` on state-changing `/api/` requests, which otherwise get a 403 ([#289](https://github.com/transformteamsg/teacher-workspace/pull/289)).

Versions stay in the `0.0.x` series while the host shell is pre-release, so this is a patch bump despite the features below.

### Features ✨

- feat(`server/handler`): time out proxied requests, with a longer limit for event streams and WebSockets ([#310](https://github.com/transformteamsg/teacher-workspace/pull/310)) ([e5c21f1](https://github.com/transformteamsg/teacher-workspace/commit/e5c21f1))
- feat(`server`): add the Groups remote app ([#325](https://github.com/transformteamsg/teacher-workspace/pull/325)) ([6177840](https://github.com/transformteamsg/teacher-workspace/commit/6177840))
- feat(`server/middleware`): respond with a 500 and log the panic when a handler panics ([#300](https://github.com/transformteamsg/teacher-workspace/pull/300)) ([17f72f9](https://github.com/transformteamsg/teacher-workspace/commit/17f72f9))
- feat(`host`): hide Posts and Student groups in release images ([#305](https://github.com/transformteamsg/teacher-workspace/pull/305)) ([8e770fc](https://github.com/transformteamsg/teacher-workspace/commit/8e770fc))
- feat(`server/middleware`): reject cross-origin and unverified state-changing `/api/` requests ([#289](https://github.com/transformteamsg/teacher-workspace/pull/289)) ([027244c](https://github.com/transformteamsg/teacher-workspace/commit/027244c))
- feat(`HomeView.tsx`): remove Student Insights from the Student Information app group ([#308](https://github.com/transformteamsg/teacher-workspace/pull/308)) ([4777e19](https://github.com/transformteamsg/teacher-workspace/commit/4777e19))
- feat(`server/internal/handler`): keep Edupass attributes only at the base role's location ([#296](https://github.com/transformteamsg/teacher-workspace/pull/296)) ([a1fc08c](https://github.com/transformteamsg/teacher-workspace/commit/a1fc08c))
- feat(`HomeView.tsx`): rename the Professional Development section to Professional Learning ([#304](https://github.com/transformteamsg/teacher-workspace/pull/304)) ([0ec218c](https://github.com/transformteamsg/teacher-workspace/commit/0ec218c))
- feat(`auth`): redirect to the Edupass end-session endpoint on sign-out ([#292](https://github.com/transformteamsg/teacher-workspace/pull/292)) ([5d06a2b](https://github.com/transformteamsg/teacher-workspace/commit/5d06a2b))
- feat(`server/config`): require server timeouts to be positive ([#298](https://github.com/transformteamsg/teacher-workspace/pull/298)) ([64b6ade](https://github.com/transformteamsg/teacher-workspace/commit/64b6ade))
- feat(`LoginView.tsx`): update copy to SSOE Service Desk in the failed sign-in alert ([#290](https://github.com/transformteamsg/teacher-workspace/pull/290)) ([641be5e](https://github.com/transformteamsg/teacher-workspace/commit/641be5e))

### Bug Fixes 🐛

- fix(`server/middleware`): return flush errors from the `Session`, `RequestLog`, and `Recover` response writers ([#309](https://github.com/transformteamsg/teacher-workspace/pull/309)) ([990a805](https://github.com/transformteamsg/teacher-workspace/commit/990a805))
- fix(`server/middleware`): log the committed response status and aborted or hijacked requests ([#299](https://github.com/transformteamsg/teacher-workspace/pull/299)) ([10073ee](https://github.com/transformteamsg/teacher-workspace/commit/10073ee))
- fix(`host`): reset the error boundary when navigating between remote routes ([#291](https://github.com/transformteamsg/teacher-workspace/pull/291)) ([89f7b80](https://github.com/transformteamsg/teacher-workspace/commit/89f7b80))
- fix(`server/session`): stop a session's user sharing its attributes with callers ([#285](https://github.com/transformteamsg/teacher-workspace/pull/285)) ([aa0a014](https://github.com/transformteamsg/teacher-workspace/commit/aa0a014))
- fix(`server/middleware`): prefix the session cookie with `__Host-` when `TW_SESSION_SECURE` is true ([#283](https://github.com/transformteamsg/teacher-workspace/pull/283)) ([86b5975](https://github.com/transformteamsg/teacher-workspace/commit/86b5975))

### Refactors ♻️

- refactor(`server/internal/middleware`): rename `require_auth.go` to `requireauth.go` ([#311](https://github.com/transformteamsg/teacher-workspace/pull/311)) ([459e7b7](https://github.com/transformteamsg/teacher-workspace/commit/459e7b7))

### Chores 🧹

- chore(`sast.yml`): add CodeQL scanning for Go, TypeScript and workflows ([#314](https://github.com/transformteamsg/teacher-workspace/pull/314)) ([5a3b215](https://github.com/transformteamsg/teacher-workspace/commit/5a3b215))
- chore(`auth`): log the Edupass ID and CES email on sign-in lines written after the claims are decoded ([#288](https://github.com/transformteamsg/teacher-workspace/pull/288)) ([66e6b4f](https://github.com/transformteamsg/teacher-workspace/commit/66e6b4f))

## 0.0.6 (2026-10-29)

Updates the sidebar, header and home page to the new design, adds the favicon, shows specific alerts when sign-in is refused, and carries the teacher's school code to remote app backends as a `school_code` claim in the TW JWT. Sign-in now rejects Edupass base roles whose location code is not four digits, and signing out no longer lets a request in flight restore the session. No required configuration changes, but the default `TW_SESSION_DEFAULT_TTL` drops from `3h` to `1h`: set it explicitly to keep the old lifetime ([#279](https://github.com/transformteamsg/teacher-workspace/pull/279)). Sessions signed in before the upgrade carry no school code, so remote app requests from them fail until the teacher signs in again.

Versions stay in the `0.0.x` series while the host shell is pre-release, so this is a patch bump despite the features below.

### Features ✨

- feat(`server/config`): shorten the default unauthenticated session TTL to 1h ([#279](https://github.com/transformteamsg/teacher-workspace/pull/279)) ([93eee6d](https://github.com/transformteamsg/teacher-workspace/commit/93eee6d))
- feat(`server/proxy`): add `school_code` claim to the TW JWT ([#272](https://github.com/transformteamsg/teacher-workspace/pull/272)) ([67bcfee](https://github.com/transformteamsg/teacher-workspace/commit/67bcfee))
- feat(`server/handler`): forward `account` to the mock Edupass from `authEdupass` in development ([#262](https://github.com/transformteamsg/teacher-workspace/pull/262)) ([59bad63](https://github.com/transformteamsg/teacher-workspace/commit/59bad63))
- feat(`host`): update the sidebar, header and home page to the sandbox design ([#263](https://github.com/transformteamsg/teacher-workspace/pull/263)) ([0a2cdc5](https://github.com/transformteamsg/teacher-workspace/commit/0a2cdc5))
- feat(`host`): add the Teacher Workspace favicon ([#264](https://github.com/transformteamsg/teacher-workspace/pull/264)) ([7b06ad8](https://github.com/transformteamsg/teacher-workspace/commit/7b06ad8))
- feat(`server/auth`): reject Edupass base roles whose location code is not four digits ([#250](https://github.com/transformteamsg/teacher-workspace/pull/250)) ([9804d7e](https://github.com/transformteamsg/teacher-workspace/commit/9804d7e))
- feat(`host/login`): show specific sign-in refusal alerts ([#226](https://github.com/transformteamsg/teacher-workspace/pull/226)) ([0de1722](https://github.com/transformteamsg/teacher-workspace/commit/0de1722))

### Bug Fixes 🐛

- fix(`server/session`): stop a request in flight at sign-out from restoring the session ([#227](https://github.com/transformteamsg/teacher-workspace/pull/227)) ([135a52f](https://github.com/transformteamsg/teacher-workspace/commit/135a52f))

### Chores 🧹

- chore(`mise.toml`): bump `min_version` to `2026.10.20` ([#277](https://github.com/transformteamsg/teacher-workspace/pull/277)) ([58a3866](https://github.com/transformteamsg/teacher-workspace/commit/58a3866))
- chore(`deps`): bump `shadcn` from `4.11.0` to `4.22.1` ([#273](https://github.com/transformteamsg/teacher-workspace/pull/273)) ([4bf76fc](https://github.com/transformteamsg/teacher-workspace/commit/4bf76fc))
- chore(`toolchain`): bump `node` from `24.19.0` to `24.22.1` ([#269](https://github.com/transformteamsg/teacher-workspace/pull/269)) ([0adcc4c](https://github.com/transformteamsg/teacher-workspace/commit/0adcc4c))
- chore(`toolchain`): require mise `2026.10.19` or newer ([#268](https://github.com/transformteamsg/teacher-workspace/pull/268)) ([abc037c](https://github.com/transformteamsg/teacher-workspace/commit/abc037c))
- chore(`deps`): bump `express` from `5.2.1` to `5.3.0` ([#270](https://github.com/transformteamsg/teacher-workspace/pull/270)) ([b02dc79](https://github.com/transformteamsg/teacher-workspace/commit/b02dc79))

## 0.0.5 (2026-10-22)

Loads Student Insights from its remote app at `/students`, in place of the placeholder page, and shows a helpful 404 page for unknown URLs. No configuration changes: the Student Insights remote is registered as `student_insights` and must expose `./App`.

Versions stay in the `0.0.x` series while the host shell is pre-release, so this is a patch bump despite the features below.

### Features ✨

- feat(`host`): show a helpful 404 page for unknown URLs ([#253](https://github.com/transformteamsg/teacher-workspace/pull/253)) ([198cb71](https://github.com/transformteamsg/teacher-workspace/commit/198cb71))
- feat: load Student Insights from its remote app at `/students` ([#251](https://github.com/transformteamsg/teacher-workspace/pull/251)) ([a5f6fb5](https://github.com/transformteamsg/teacher-workspace/commit/a5f6fb5))

### Chores 🧹

- chore(`deps`): bump `go` from `1.27.1` to `1.27.3` ([#257](https://github.com/transformteamsg/teacher-workspace/pull/257)) ([07620f6](https://github.com/transformteamsg/teacher-workspace/commit/07620f6))
- chore(`deps`): bump `tailwindcss` from `4.3.0` to `4.3.3` and `@rsbuild/plugin-tailwindcss` from `2.0.2` to `2.0.3` ([#245](https://github.com/transformteamsg/teacher-workspace/pull/245)) ([996d61e](https://github.com/transformteamsg/teacher-workspace/commit/996d61e))
- chore(`deps`): bump `@module-federation/enhanced` and `@module-federation/rsbuild-plugin` from `2.5.1` to `2.9.2` ([#242](https://github.com/transformteamsg/teacher-workspace/pull/242)) ([2c9e9c2](https://github.com/transformteamsg/teacher-workspace/commit/2c9e9c2))
- chore(`deps`): bump `@rsbuild/core` from `2.0.15` to `2.2.13` and `@rsbuild/plugin-react` from `2.0.1` to `2.1.1` ([#241](https://github.com/transformteamsg/teacher-workspace/pull/241)) ([5f9d217](https://github.com/transformteamsg/teacher-workspace/commit/5f9d217))

## 0.0.4 (2026-10-21)

Adds a profile menu in the top right corner that shows the signed-in teacher's name, email and role, and carries the teacher's email to remote app backends as an `email` claim in the TW JWT. No configuration changes.

Versions stay in the `0.0.x` series while the host shell is pre-release, so this is a patch bump despite the features below.

### Features ✨

- feat: show the teacher's name, email and role in a profile menu ([#221](https://github.com/transformteamsg/teacher-workspace/pull/221)) ([0ce6d7b](https://github.com/transformteamsg/teacher-workspace/commit/0ce6d7b))
- feat(`server/proxy`): add `email` claim to the TW JWT ([#225](https://github.com/transformteamsg/teacher-workspace/pull/225)) ([d03cbd3](https://github.com/transformteamsg/teacher-workspace/commit/d03cbd3))

### Refactors ♻️

- refactor(`server/proxy`): log an incomplete session user with one check ([#229](https://github.com/transformteamsg/teacher-workspace/pull/229)) ([076dcda](https://github.com/transformteamsg/teacher-workspace/commit/076dcda))

### Chores 🧹

- chore(`deps`): bump `oxfmt` from `0.54.0` to `0.72.0` ([#232](https://github.com/transformteamsg/teacher-workspace/pull/232)) ([7c65ca5](https://github.com/transformteamsg/teacher-workspace/commit/7c65ca5))
- chore(`deps`): bump `oxlint` from `1.69.0` to `1.87.0` ([#231](https://github.com/transformteamsg/teacher-workspace/pull/231)) ([c2d6f9c](https://github.com/transformteamsg/teacher-workspace/commit/c2d6f9c))
- chore(`deps`): bump `lefthook` from `2.1.9` to `2.2.1` ([#230](https://github.com/transformteamsg/teacher-workspace/pull/230)) ([70278a0](https://github.com/transformteamsg/teacher-workspace/commit/70278a0))

## 0.0.3 (2026-10-19)

Completes Edupass sign-in end to end: `private_key_jwt` client authentication, ID token claim validation, role resolution into the session, a sign-in gate that sends signed-out page loads to `/login`, and sign-out. The proxied TW JWT now carries `sub` and role claims, and the session package is reworked to carry a CSRF token.

Configuration is regrouped by Edupass and by remote app, which renames env vars: update each deployed environment before deploying this version, using the migration table in [#194](https://github.com/transformteamsg/teacher-workspace/pull/194). The session cookie's `Secure` attribute now comes from `TW_SESSION_SECURE` (default `true`), and the remote app backend signing keys and base URLs no longer have defaults.

Versions stay in the `0.0.x` series while the host shell is pre-release, so this is a patch bump despite the features below.

### Features ✨

- feat(`auth`): sign out of Teacher Workspace ([#217](https://github.com/transformteamsg/teacher-workspace/pull/217)) ([0ffdfa0](https://github.com/transformteamsg/teacher-workspace/commit/0ffdfa0))
- feat(`server/proxy`): add `sub` claim to the TW JWT ([#215](https://github.com/transformteamsg/teacher-workspace/pull/215)) ([4b66d4e](https://github.com/transformteamsg/teacher-workspace/commit/4b66d4e))
- feat(`server`): redirect unauthenticated access to `/login` ([#203](https://github.com/transformteamsg/teacher-workspace/pull/203)) ([e8f2a51](https://github.com/transformteamsg/teacher-workspace/commit/e8f2a51))
- feat(`server/proxy`): add role claims to the TW JWT ([#212](https://github.com/transformteamsg/teacher-workspace/pull/212)) ([1fba00a](https://github.com/transformteamsg/teacher-workspace/commit/1fba00a))
- feat(`server/auth`): drop Edupass base roles at MOE Kindergarten schools before resolution ([#202](https://github.com/transformteamsg/teacher-workspace/pull/202)) ([fa12f21](https://github.com/transformteamsg/teacher-workspace/commit/fa12f21))
- feat(`server/auth`): validate Edupass ID token claims on sign-in ([#200](https://github.com/transformteamsg/teacher-workspace/pull/200)) ([ff8621c](https://github.com/transformteamsg/teacher-workspace/commit/ff8621c))
- feat(`server/auth`): resolve Edupass roles into the session role and attributes ([#199](https://github.com/transformteamsg/teacher-workspace/pull/199)) ([c3244c3](https://github.com/transformteamsg/teacher-workspace/commit/c3244c3))
- feat(`server`): add `private_key_jwt` authentication method ([#176](https://github.com/transformteamsg/teacher-workspace/pull/176)) ([5ff58a7](https://github.com/transformteamsg/teacher-workspace/commit/5ff58a7))
- feat: rework sessions and group config by Edupass and remote apps ([#194](https://github.com/transformteamsg/teacher-workspace/pull/194)) ([840057b](https://github.com/transformteamsg/teacher-workspace/commit/840057b))
- feat(`apps/mock-edupass`): add `private_key_jwt` authentication method ([#190](https://github.com/transformteamsg/teacher-workspace/pull/190)) ([c7c358e](https://github.com/transformteamsg/teacher-workspace/commit/c7c358e))
- feat(`mock-edupass`): generate signing keys on every server start ([#175](https://github.com/transformteamsg/teacher-workspace/pull/175)) ([e290e96](https://github.com/transformteamsg/teacher-workspace/commit/e290e96))
- feat(`apps/mock-edupass`): emit the Edupass roles claim ([#179](https://github.com/transformteamsg/teacher-workspace/pull/179)) ([2716817](https://github.com/transformteamsg/teacher-workspace/commit/2716817))
- feat(`login`): integration for login & Edupass end-to-end flow ([#155](https://github.com/transformteamsg/teacher-workspace/pull/155)) ([46db08c](https://github.com/transformteamsg/teacher-workspace/commit/46db08c))

### Bug Fixes 🐛

- fix(`server/auth`): attach `provider` to every Edupass auth log ([#205](https://github.com/transformteamsg/teacher-workspace/pull/205)) ([3a86380](https://github.com/transformteamsg/teacher-workspace/commit/3a86380))
- fix(`config`): drop defaults for API proxy signing keys and base URLs ([#170](https://github.com/transformteamsg/teacher-workspace/pull/170)) ([0638597](https://github.com/transformteamsg/teacher-workspace/commit/0638597))
- fix(`handler`): answer 404 for directories under `/static/` ([#165](https://github.com/transformteamsg/teacher-workspace/pull/165)) ([f15d06a](https://github.com/transformteamsg/teacher-workspace/commit/f15d06a))
- fix(deps): bump `moby/go-archive` to `0.3.3` to patch tar path traversal ([#158](https://github.com/transformteamsg/teacher-workspace/pull/158)) ([72f1e14](https://github.com/transformteamsg/teacher-workspace/commit/72f1e14))
- fix(deps): bump js-yaml to 4.3.2 to patch DoS vulnerability ([#157](https://github.com/transformteamsg/teacher-workspace/pull/157)) ([f4eb768](https://github.com/transformteamsg/teacher-workspace/commit/f4eb768))

### Refactors ♻️

- refactor(`server/auth`): simplify the Edupass token exchange and its failure logs ([#211](https://github.com/transformteamsg/teacher-workspace/pull/211)) ([77ddb3b](https://github.com/transformteamsg/teacher-workspace/commit/77ddb3b))
- refactor(`go.mod`): rename module to match the repository ([#204](https://github.com/transformteamsg/teacher-workspace/pull/204)) ([8816abc](https://github.com/transformteamsg/teacher-workspace/commit/8816abc))

### Chores 🧹

- chore(`CODEOWNERS`): add default reviewers ([#223](https://github.com/transformteamsg/teacher-workspace/pull/223)) ([abe5457](https://github.com/transformteamsg/teacher-workspace/commit/abe5457))
- chore(`host`): switch to the variable Inter font ([#222](https://github.com/transformteamsg/teacher-workspace/pull/222)) ([9a9470b](https://github.com/transformteamsg/teacher-workspace/commit/9a9470b))

### Documentation 📚

- docs: fix the `CONTRIBUTING.md` import and split out Go test conventions ([#197](https://github.com/transformteamsg/teacher-workspace/pull/197)) ([174879b](https://github.com/transformteamsg/teacher-workspace/commit/174879b))
- docs: unwrap markdown lines and enforce it with oxfmt ([#150](https://github.com/transformteamsg/teacher-workspace/pull/150)) ([290d82b](https://github.com/transformteamsg/teacher-workspace/commit/290d82b))

## 0.0.2 (2026-09-18)

Fixes the published image, which could not open a TLS connection to the session store, and carries the Edupass sign-in plumbing, runtime remote resolution and the first-login modal that landed since 0.0.1.

Versions stay in the `0.0.x` series while the host shell is pre-release, so this is a patch bump despite the features below.

### Features ✨

- feat(`server/auth`): support return_to on the Edupass sign-in route ([#140](https://github.com/transformteamsg/teacher-workspace/pull/140)) ([2a45eb9](https://github.com/transformteamsg/teacher-workspace/commit/2a45eb9))
- feat(`server`, `auth`): add the Edupass OIDC client and login routes ([#126](https://github.com/transformteamsg/teacher-workspace/pull/126)) ([090d08e](https://github.com/transformteamsg/teacher-workspace/commit/090d08e))
- feat(`host`): Welcome Modal for first login ([#129](https://github.com/transformteamsg/teacher-workspace/pull/129)) ([36f277a](https://github.com/transformteamsg/teacher-workspace/commit/36f277a))
- feat(host/remotes): resolve Module Federation remote entries at runtime (URL) ([#125](https://github.com/transformteamsg/teacher-workspace/pull/125)) ([134aa2f](https://github.com/transformteamsg/teacher-workspace/commit/134aa2f))

### Bug Fixes 🐛

- fix(`Dockerfile`): install `ca-certificates` in the production stage ([#153](https://github.com/transformteamsg/teacher-workspace/pull/153)) ([6e4c1c4](https://github.com/transformteamsg/teacher-workspace/commit/6e4c1c4))
- fix(host): use primary color token instead of hardcoded hex ([#151](https://github.com/transformteamsg/teacher-workspace/pull/151)) ([86559f1](https://github.com/transformteamsg/teacher-workspace/commit/86559f1))
- fix(`compose.yml`): password-protect Valkey and bind ports to loopback ([#136](https://github.com/transformteamsg/teacher-workspace/pull/136)) ([74ec736](https://github.com/transformteamsg/teacher-workspace/commit/74ec736))

### Chores 🧹

- chore(valkey): pin local and test to 9.1 ([#146](https://github.com/transformteamsg/teacher-workspace/pull/146)) ([de15618](https://github.com/transformteamsg/teacher-workspace/commit/de15618))
- chore(`release.yml`): trigger on push to `main` ([#138](https://github.com/transformteamsg/teacher-workspace/pull/138)) ([0f3d417](https://github.com/transformteamsg/teacher-workspace/commit/0f3d417))
- chore(`toolchain`): pin local tools with mise and lockfile ([#141](https://github.com/transformteamsg/teacher-workspace/pull/141)) ([9cdb154](https://github.com/transformteamsg/teacher-workspace/commit/9cdb154))
- chore(`compose.yml`): remove RedisInsight ([#144](https://github.com/transformteamsg/teacher-workspace/pull/144)) ([453253e](https://github.com/transformteamsg/teacher-workspace/commit/453253e))

### Documentation 📚

- docs: adr for local development ([#109](https://github.com/transformteamsg/teacher-workspace/pull/109)) ([cc059a6](https://github.com/transformteamsg/teacher-workspace/commit/cc059a6))
- docs: adr for release strategy ([#122](https://github.com/transformteamsg/teacher-workspace/pull/122)) ([0b7ae42](https://github.com/transformteamsg/teacher-workspace/commit/0b7ae42))

## 0.0.1 (2026-09-09)

### Experimental 🧪

- Initial release to validate the release workflow
