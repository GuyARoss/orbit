import Layout from '../components/layout'
import { Code, Section, Table } from '../components/content'

const ProjectStructure = () => (
    <Layout id="project-structure" description="Learn which files you write, which files Orbit generates, and how to keep a separate frontend directory.">
        <Section id="source" title="Source files">
            <p>Run Orbit from the project root. In the <a href="./quickstart.html">quickstart</a>, the Go module and frontend live side by side.</p>
            <Code lang="text">{`hello-orbit/
├── go.mod
├── main.go
├── package.json
├── pages/
│   └── hello.jsx
├── components/
│   └── greeting.jsx
└── public/
    └── index.html`}</Code>
            <p>Only <code>pages/</code> is required for page discovery. Orbit reads files there and one directory below it. Keep reusable components outside that tree so Orbit won’t treat each one as a page.</p>
            <Table headings={['File', 'How Orbit uses it']} rows={[
                ['.jsx, .tsx', 'A React component with a default export. Use an uppercase component name.'],
                ['.js, .ts', 'A default function that runs on the browser load event. Declaration files ending in .d.ts are skipped.'],
                ['.css', 'An imported stylesheet with locally scoped classes.'],
                ['.html', 'Imported as text. The public HTML template is read separately.'],
            ]} />
        </Section>
        <Section id="template" title="Customize the HTML">
            <p>Use <code>public/index.html</code> to share head and body content across pages. Use plain opening and closing tags for <code>head</code> and <code>body</code> so the template reader can find them.</p>
            <Code file="public/index.html" lang="markup">{`<!doctype html>
<html>
<head>
    <title>Hello Orbit</title>
    <meta name="viewport" content="width=device-width, initial-scale=1">
</head>
<body>
    <header>Mission control</header>
</body>
</html>`}</Code>
            <p>Orbit creates a mount point for each React page. Add your own target element for <a href="./javascript.html">vanilla JavaScript</a>. Serve any other files referenced by the template yourself.</p>
        </Section>
        <Section id="output" title="Generated files">
            <Code>orbit build --package_name=orbitgen</Code>
            <Table headings={['Path', 'Contents']} rows={[
                ['orbitgen/orb_env.go', 'Page constants, route metadata, renderer code, and cache versions.'],
                ['orbitgen/orb_http.go', 'HTTP handlers and the asset server mounted at /p/.'],
                ['orbitgen/orb_test.go', 'Tests for the generated HTTP package.'],
                ['.orbit/dist/', 'Page scripts and, for server rendering, stylesheets and pre-rendered pages.'],
                ['.orbit/base/', 'Build files including the optional Node.js renderer.'],
                ['.orbit/assets/', 'The protocol definition used by the renderer.'],
            ]} />
            <p>Make your changes in source files. Orbit rewrites generated code on subsequent builds. The default package name is <code>orbit</code>. The guides use <code>orbitgen</code> consistently so it’s clear which package to import.</p>
        </Section>
        <Section id="separate" title="Use a frontend directory">
            <p>For a project with <code>ui/pages/</code>, <code>ui/node_modules/</code> and <code>ui/public/</code>, set each path relative to the working directory. The Go package still goes in <code>./orbitgen</code>.</p>
            <Code>{`orbit dev --package_name=orbitgen --app_entry=. \\
  --app_dir=./ui --node_modules_dir=./ui/node_modules \\
  --public_path=./ui/public/index.html`}</Code>
            <p>Use the same path flags for your production build. See the <a href="./api-commands.html#base-flags">CLI reference</a> for defaults.</p>
        </Section>
    </Layout>
)

export default ProjectStructure
