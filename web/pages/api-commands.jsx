import Layout from '../components/layout'
import { Code, Note, Section, Table } from '../components/content'

const flags = ['Flag', 'Default', 'Purpose']

const CliReference = () => (
    <Layout id="api-commands" description="Find a command, check its defaults, and see which paths Orbit reads and writes.">
        <Section id="base-flags" title="Project paths">
            <p>Run commands from the project root. Paths are relative to your working directory. To see the flags supported by your installed CLI, run <code>orbit help</code> or <code>orbit dev --help</code>.</p>
            <Table headings={flags} rows={[
                ['--app_dir', './', 'Frontend root containing pages/.'],
                ['--package_name', 'orbit', 'Directory and package name for generated Go files.'],
                ['--out_dir', './', 'Parent of the generated package. Also the project directory for init.'],
                ['--public_path', './public/index.html', 'Optional HTML template for the shared head and body.'],
                ['--node_modules_dir', './node_modules', 'Additional package search path for esbuild.'],
                ['--experimental', 'Off', 'Enable optional features such as ssr.'],
            ]} />
            <p>Setting <code>--app_dir</code> leaves the other paths unchanged. See the <a href="./project-structure.html#separate">split project example</a>.</p>
        </Section>
        <Section id="init" title="orbit init">
            <p>Initialize a new frontend. The prompts collect package metadata and Orbit runs npm install for React, React DOM, and React Router. Create your own <code>pages/</code> directory, Go module, and server entry.</p>
            <Code>orbit init --package_name=orbitgen</Code>
            <Note warning>This command writes <code>package.json</code>. In an existing project, keep your manifest and <a href="./react-guide.html#setup">install the dependencies yourself</a>.</Note>
        </Section>
        <Section id="dev" title="orbit dev">
            <p>Build once in development mode, watch the frontend, and refresh the browser. Add <code>--app_entry</code> to <a href="./development.html">manage the Go server</a>.</p>
            <Code>orbit dev --package_name=orbitgen --app_entry=.</Code>
            <Table headings={flags} rows={[
                ['--app_entry', 'Unset', 'Go file or main package to build and restart. Use main.go, . or ./cmd/server.'],
                ['--hot_reload_port', '3005', 'Local browser reload WebSocket port.'],
                ['--timeout', '500 ms', 'Delay after the last filesystem event before processing an edit.'],
                ['--same_file_timeout', '500 ms', 'Minimum interval between rebuilds triggered by the same file.'],
            ]} />
            <p>Supply times as integer milliseconds, for example <code>--timeout=200</code>. Open your Go server’s HTTP address in the browser.</p>
        </Section>
        <Section id="build" title="orbit build">
            <p>Bundle pages with esbuild and generate the Go package. Compile or run your Go app separately after generation.</p>
            <Code>{`orbit build --package_name=orbitgen
go build -o server .`}</Code>
            <Table headings={flags} rows={[
                ['--mode', 'production', 'Use development for readable scripts without a watcher.'],
                ['--audit_path', 'Unset', 'Write page names and bundle keys to a file.'],
                ['--dep_map_out_dir', 'Unset', 'Write page-to-import relationships to a file for the dependency graph.'],
                ['--spa_entry_path', 'Unset', 'Bundle just one entry relative to the app root and skip Go generation.'],
                ['--spa_out_dir', './dist', 'Destination directory for a standalone page and script.'],
            ]} />
            <p>The default browser target is ES2018. TypeScript types are stripped during bundling. See <a href="./deployment.html">deployment</a> for the files to ship.</p>
        </Section>
        <Section id="deploy" title="orbit deploy">
            <p>Generate HTML locally for React pages without props. Install the <a href="./experimental.html#dependencies">SSR dependencies</a> first. The command writes to <code>./static</code> by default. Use <code>--static_out_dir</code> to change the destination.</p>
            <Code>orbit deploy --static_out_dir=./site</Code>
            <p>Publish the output directory using your hosting provider. See <a href="./deployment.html#static">static HTML exports</a> for an example.</p>
        </Section>
        <Section id="tools" title="orbit tool">
            <h3 id="tool-dependgraph">Dependency graph</h3>
            <p>Generate the dependency map with a build, then pass the resulting file to <code>dependgraph</code>. The tool writes an HTML visualization and attempts to open it in your browser.</p>
            <Code>{`orbit build --package_name=orbitgen --dep_map_out_dir=deps.audit
orbit tool dependgraph deps.audit --graph=avsd`}</Code>
            <p>Choose <code>avsd</code> (the default) or <code>dracula</code> for <code>--graph</code>. Despite its name, <code>--dep_map_out_dir</code> takes a filename.</p>
        </Section>
        <Section id="clean" title="orbit clean">
            <p>Remove the working directory’s <code>.orbit/</code> tree. Stop any running watcher first. The generated Go package, standalone output, and static exports remain on disk. Rebuild before starting the application again.</p>
        </Section>
        <Section id="experimental" title="Other commands">
            <Table headings={['Command', 'Result']} rows={[
                ['orbit experimental', 'Lists available experiments. Use --experimental=ssr to enable React server rendering.'],
                ['orbit version', 'Prints the installed CLI version.'],
                ['orbit help build', 'Shows usage and flags for a command.'],
                ['orbit completion --help', 'Lists shell completion options.'],
            ]} />
        </Section>
        <Section id="upgrade" title="Upgrading from Webpack">
            <p>Run <code>orbit build</code> with your existing package name to regenerate Go code and assets together. Remove Webpack, Babel, SWC, and their loaders if no other tools use them. The legacy <code>--experimental=swc</code> setting prints a warning.</p>
            <p>Keep the polyfills your browsers need. Confirm that your React dependency provides the automatic JSX runtime. For server rendering, deploy the generated stylesheets alongside the scripts.</p>
            <h3>CLI flags from v0.21.0</h3>
            <p>Update older build scripts to use the new flag names. For a single development build, use <code>orbit build --mode=development</code>.</p>
            <Table headings={['Previous flag', 'Replacement']} rows={[
                ['--webdir', <code>--app_dir</code>],
                ['--out', <code>--out_dir</code>],
                ['--pacname', <code>--package_name</code>],
                ['--publicdir', <code>--public_path</code>],
                ['--nodemod', <code>--node_modules_dir</code>],
                ['--depout', <code>--dep_map_out_dir</code>],
                ['--auditpage', <code>--audit_path</code>],
                ['--hotreloadport', <code>--hot_reload_port</code>],
                ['--samefiletimeout', <code>--same_file_timeout</code>],
                ['--staticout', <code>--static_out_dir</code>],
                ['--terminateonstartup', 'Removed'],
            ]} />
        </Section>
    </Layout>
)

export default CliReference
