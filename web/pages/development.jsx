import Layout from '../components/layout'
import { Code, Section, Table } from '../components/content'

const Development = () => (
    <Layout id="development" description="Choose who runs the Go process, see what triggers a rebuild, and tune the file watcher.">
        <Section id="managed" title="Let Orbit run Go">
            <p>Use <code>--app_entry</code> to have Orbit compile the application, start it, and restart it after Go changes. Run one of these commands from the module root.</p>
            <Code>{`# All files in the current main package
orbit dev --package_name=orbitgen --app_entry=.

# A separate main package
orbit dev --package_name=orbitgen --app_entry=./cmd/server

# A single-file app
orbit dev --package_name=orbitgen --app_entry=main.go`}</Code>
            <p>Use a package path if your app spans multiple Go files. The value goes to <code>go build</code>. A file path compiles just that file. Press <kbd>Ctrl</kbd> + <kbd>C</kbd> to stop Orbit and the server it started.</p>
        </Section>
        <Section id="separate" title="Run Go separately">
            <p>Omit <code>--app_entry</code> when using a debugger or another process manager. Start the watcher first so your generated Go package exists.</p>
            <Code file="Terminal 1">orbit dev --package_name=orbitgen</Code>
            <Code file="Terminal 2">go run .</Code>
            <p>Open the address set by your Go application. Orbit handles browser refreshes. Restart the Go process yourself when the generated package or your Go source changes. Stopping Orbit leaves your process running.</p>
        </Section>
        <Section id="watcher" title="What triggers a reload?">
            <Table headings={['Change', 'With --app_entry']} rows={[
                ['JS, JSX, TS, TSX, CSS', 'Orbit rebuilds affected open pages and refreshes the browser. A page edited while closed rebuilds when you visit it.'],
                ['Page or route', 'Adding or removing pages, renaming exports, or changing route declarations updates the generated package and restarts Go.'],
                ['Go source', 'Orbit compiles a replacement first. If compilation fails, the last working app keeps serving requests.'],
                ['go.mod, go.sum, go.work', 'The watcher rebuilds the Go app. Test files and vendor directories are skipped.'],
            ]} />
            <p>After a build error, check the terminal, fix the file, and save again. In development, the browser console helper <code>getManifest()</code> shows the data the page received.</p>
        </Section>
        <Section id="ports" title="Ports and timing">
            <p>The reload WebSocket listens on localhost port <code>3005</code>. Your app chooses its own HTTP port. The quickstart uses <code>3030</code>. When running two projects, give each a separate HTTP port and reload port.</p>
            <Code>orbit dev --package_name=orbitgen --app_entry=. --hot_reload_port=3006</Code>
            <p>The watcher waits 500 ms for edits to settle and spaces repeated builds for the same file by 500 ms. Adjust <a href="./api-commands.html#dev">the timing flags</a> for your editor.</p>
        </Section>
    </Layout>
)

export default Development
