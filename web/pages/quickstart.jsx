import Layout from '../components/layout'
import { Code, Note, Section } from '../components/content'

const Quickstart = () => (
    <Layout id="quickstart" description="Create a React page, pass it a name from Go, and see changes in your browser.">
        <Section id="prerequisites" title="Prerequisites">
            <p>Install <a href="https://go.dev/doc/install">Go</a> 1.18 or later to build Orbit and run the HTTP server. This React example also uses <a href="https://nodejs.org/en/download">Node.js and npm</a> to install frontend packages.</p>
            <Code>{`go version
node --version
npm --version`}</Code>
        </Section>
        <Section id="installation" title="Install Orbit">
            <p>Install the latest release of the Orbit CLI from any directory.</p>
            <Code>go install github.com/GuyARoss/orbit@latest</Code>
            <p>Run <code>orbit version</code> to verify the installation. If your shell can’t find Orbit, <a href="./troubleshooting.html#version">check your PATH</a>.</p>
        </Section>
        <Section id="create" title="Create a project">
            <p>Create a project directory, initialize a Go module, and install React.</p>
            <Code>{`mkdir hello-orbit
cd hello-orbit
go mod init example.com/hello
mkdir pages
npm install react@16.14.0 react-dom@16.14.0`}</Code>
            <p>These versions match the examples in this repository. Orbit includes esbuild and uses the automatic JSX runtime, so there’s no separate bundler to install.</p>
        </Section>
        <Section id="page" title="Write a React page">
            <p>Save the following file. The named component <code>Hello</code> gives Orbit the name for the Go constant <code>HelloPage</code>.</p>
            <Code file="pages/hello.jsx" lang="jsx">{`const Hello = ({ name }) => {
    return <h1>Hello, {name}!</h1>
}

export default Hello`}</Code>
        </Section>
        <Section id="handler" title="Serve the page from Go">
            <p>The handler below passes a map with one key, <code>name</code>. The development command in the next step creates the local <code>orbitgen</code> package before it compiles your app.</p>
            <Code file="main.go" lang="go">{`package main

import (
    "log"
    "net/http"

    "example.com/hello/orbitgen"
)

func main() {
    app, err := orbitgen.New()
    if err != nil {
        log.Fatal(err)
    }

    app.HandleFunc("/", func(c *orbitgen.Request) {
        c.RenderPage(orbitgen.HelloPage, map[string]string{"name": "Ada"})
    })

    log.Fatal(http.ListenAndServe(":3030", app.Serve()))
}`}</Code>
            <Note>If you chose a different module name, replace <code>example.com/hello</code> in the import with the module path in your <code>go.mod</code>.</Note>
        </Section>
        <Section id="run" title="Run the app">
            <Code>orbit dev --package_name=orbitgen --app_entry=.</Code>
            <p>Open <a href="http://localhost:3030">localhost:3030</a>. You should see <strong>Hello, Ada!</strong> Change the greeting in the JSX file and save. Orbit refreshes your browser. Change the name in Go and Orbit also rebuilds and restarts your app.</p>
            <p>Press <kbd>Ctrl</kbd> + <kbd>C</kbd> to stop both processes. To run Go under a debugger, follow the <a href="./development.html#separate">separate server setup</a>.</p>
        </Section>
        <Section id="build" title="Try a production build">
            <p>Stop development first. Build the browser assets and Go package, then start the app without the watcher.</p>
            <Code>{`orbit build --package_name=orbitgen
go run .`}</Code>
            <p>Reload the same URL. The greeting should still work. Next, <a href="./routing.html#slugs">read a name from the URL</a> or <a href="./styling.html">style the greeting</a>.</p>
        </Section>
    </Layout>
)

export default Quickstart
