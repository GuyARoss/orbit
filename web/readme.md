# Orbit documentation

Run these commands from `web/` with Go, Node.js, npm, and Python 3 installed.

```sh
npm ci
npm run dev
```

Open [the preview](http://127.0.0.1:8080). The preview rebuilds when you edit
`pages/`, `components/`, or `public/`. Refresh your browser after the build.
The renderer needs port 3024 during builds.

Edit the JSX source for page content. Add new pages to
`components/navigation.js`. The shared CSS, browser behavior, and artwork
live in `../docs/styles/`, `../docs/site.js`, and `../docs/assets/`.

Run `npm run build` for a single export. It runs Orbit from this checkout,
adds titles and the search index, copies fonts and licenses, and checks
local links. Commit the generated pages in `../docs/` with the source changes.
