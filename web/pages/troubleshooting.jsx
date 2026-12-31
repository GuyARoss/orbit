import Layout from '../components/layout'
import { Code, Section } from '../components/content'

const Troubleshooting = () => (
    <Layout id="troubleshooting" description="Start with the symptom you see in the terminal or browser. These checks cover the most common setup and rendering problems.">
        <Section id="version" title="Unknown flag or missing CLI">
            <p>If your shell can’t find Orbit, check <code>go env GOBIN</code>. When it’s empty, look in the <code>bin</code> directory under <code>go env GOPATH</code>. Add that directory to your shell’s search path.</p>
            <p>For an unknown flag, run <code>orbit dev --help</code> or <code>orbit build --help</code> to check the spelling. Look for a second executable earlier on your path with <code>command -v orbit</code> or <code>Get-Command orbit</code> in PowerShell.</p>
            <p>The <a href="./quickstart.html#installation">Quickstart</a> installs the latest release. For features merged into <code>master</code> since that release, install the development build from any directory.</p>
            <Code>{`go install github.com/GuyARoss/orbit@master
orbit version`}</Code>
        </Section>
        <Section id="pages" title="Missing page or Go package">
            <p>Run from the directory containing <code>pages/</code> or set <code>--app_dir</code>. Orbit discovers files in that directory and its immediate subdirectories. Use a named default export, and capitalize the component name for JSX.</p>
            <Code>orbit build --package_name=orbitgen --audit_path=pages.audit</Code>
            <p>Check the audit file for the page. Confirm that your Go import starts with the module path from <code>go.mod</code> and ends with the generated directory. Keep the same package name in development and production.</p>
        </Section>
        <Section id="imports" title="Cannot resolve a module">
            <p>Install frontend dependencies where the page can import them. For a missing <code>react/jsx-runtime</code>, check your installed React version. The <a href="./react-guide.html#setup">React example</a> uses React and React DOM 16.14.</p>
            <p>When the frontend lives in a subdirectory, <a href="./project-structure.html#separate">set the package and template paths</a>. A relative import resolves from the file that imports it.</p>
        </Section>
        <Section id="reload" title="Server or browser won’t reload">
            <p><code>orbit dev</code> alone watches frontend files. Start Go separately or pass <code>--app_entry=.</code> to let Orbit run it. If your package spans multiple files, use its directory instead of one <code>main.go</code> file.</p>
            <p>Open the app’s own HTTP port and check the browser console for a failed WebSocket. If port 3005 is busy, try <code>--hot_reload_port=3006</code>. A Go compilation error leaves the previous process running. Fix the terminal error and save again.</p>
        </Section>
        <Section id="assets" title="Blank page or missing styles">
            <p>Inspect requests under <code>/p/</code> in the browser’s Network panel. A 404 can mean that your app is running outside its working directory or that assets and generated Go files came from different builds.</p>
            <p>Stop the app, then rebuild the generated assets. <code>orbit clean</code> removes the entire <code>.orbit/</code> directory.</p>
            <Code>{`orbit clean
orbit build --package_name=orbitgen
go run .`}</Code>
            <p>For local styles, use the <a href="./styling.html#module">imported class map</a> instead of a literal class name. For SSR, keep each generated CSS file alongside its script.</p>
        </Section>
        <Section id="ssr" title="Renderer errors or empty exports">
            <p>Check that Node.js is on your path, the <a href="./experimental.html#dependencies">gRPC packages</a> are installed, and port 3024 is available. Stop other SSR instances before running a static export.</p>
            <p>If a page is missing from the output, check its function signature. Only React pages with no parameters qualify for static generation. For browser-dependent code, move DOM access into an effect or a click handler.</p>
        </Section>
    </Layout>
)

export default Troubleshooting
