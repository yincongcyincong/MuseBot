# MuseBot Admin UI

[Admin guide](../../../static/doc/admin.md) · [管理平台使用说明](../../../static/doc/admin_ZH.md) · [Documentation](../../../static/doc/README.md)

The Go admin service embeds [admin/adminui](../../adminui) at build time. Edit the React application here. The [router](src/router/index.jsx) maps pages to routes, [UserContext](src/context/UserContext.jsx) tracks the session, and [public/password-prompt.js](public/password-prompt.js) handles the initial password prompt.

## Local development

Run these commands in `admin/packages/adminui` with Node.js and npm.

```sh
npm ci
npm run dev
```

Vite serves the frontend. The app calls relative paths under `/user/` and `/bot/`. For a full login test, serve the UI and API from the same origin using MuseBotAdmin.

## Build and verify

- `npm run lint` checks JavaScript and JSX.
- `npm run build` writes a production build to `dist/`. Use `npm run preview` to inspect it.
- `make build` rebuilds the UI and replaces the files in `admin/adminui/`. Review the changes before committing.

After updating the embedded files, rebuild the Go service from the repository root.

```sh
go build -o MuseBotAdmin ./admin
go test ./admin/...
```
