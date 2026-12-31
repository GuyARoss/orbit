import Layout from '../components/layout'
import { Code, Section } from '../components/content'

const JavaScriptGuide = () => (
    <Layout id="javascript" description="Use a plain JavaScript function as a page. You can ship this example with Go and the Orbit CLI alone.">
        <Section id="setup" title="Start a Go module">
            <p>In an empty directory, run the following commands. If you’re using the <a href="./quickstart.html">quickstart</a> project, keep its Go module and add the files below.</p>
            <Code>{`go mod init example.com/hello
mkdir pages public`}</Code>
            <p>A page that imports only local JavaScript needs no npm packages. Skip <code>orbit init</code> for this setup.</p>
        </Section>
        <Section id="template" title="Add a target element">
            <p>Orbit runs your default function after the window loads. Give it a target in the shared HTML template.</p>
            <Code lang="markup" file="public/index.html">{`<!doctype html>
<html>
<head><title>Mission status</title></head>
<body>
    <button id="status" type="button"></button>
</body>
</html>`}</Code>
        </Section>
        <Section id="function" title="Export a function">
            <p>The function receives the JSON data supplied by Go. Use <code>textContent</code> to show text, then attach any event listeners you need. A <code>.ts</code> file uses the same calling convention.</p>
            <Code lang="javascript" file="pages/status.js">{`const Status = ({ name }) => {
    const button = document.getElementById("status")
    button.textContent = "Check in as " + name
    button.onclick = () => {
        button.textContent = name + " is online"
    }
}

export default Status`}</Code>
        </Section>
        <Section id="serve" title="Run the page">
            <Code lang="go" file="main.go">{`package main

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
        c.RenderPage(orbitgen.StatusPage, map[string]string{"name": "Ada"})
    })
    log.Fatal(http.ListenAndServe(":3030", app.Serve()))
}`}</Code>
            <Code>orbit dev --package_name=orbitgen --app_entry=.</Code>
            <p>Open <a href="http://localhost:3030">localhost:3030</a> and click <strong>Check in as Ada</strong>. The text should change to <strong>Ada is online</strong>. To include a React greeting on this page, see <a href="./micro-frontend-guide.html">micro-frontends</a>.</p>
        </Section>
    </Layout>
)

export default JavaScriptGuide
