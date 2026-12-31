import { ArrowRight, ArrowUpRight } from 'lucide-react'
import Layout from '../components/layout'
import { Card, Code, Section } from '../components/content'
import { repository } from '../components/navigation'

const IndexPage = () => (
    <Layout id="index" title="Orbit Docs" description="Build web apps with Go, React, and vanilla JavaScript. Learn how to serve pages, pass data from Go, and deploy with Orbit.">
        <header className="hero">
            <h1>Orbit Docs</h1>
            <p>Build web apps with Go and your choice of React or vanilla JavaScript.</p>
            <div className="hero-links">
                <a className="primary" href="./quickstart.html">Quickstart <ArrowRight /></a>
                <a href={repository + '/tree/master/examples'}>View examples <ArrowUpRight /></a>
            </div>
        </header>
        <Section id="installation" title="Installation">
            <p>Install the Orbit CLI with <a href="https://go.dev/doc/install">Go</a> 1.18 or later.</p>
            <div className="install"><Code>go install github.com/GuyARoss/orbit@latest</Code></div>
            <p className="install-note">Run <code>orbit version</code> to verify the installation. If the command is missing, <a href="./troubleshooting.html#version">check your PATH</a>.</p>
        </Section>
        <Section id="guides" title="Explore the guides">
            <div className="cards">
                <Card to="react-guide" color="blue">Pass data from a Go handler to a React component.</Card>
                <Card to="javascript" color="amber">Build an interactive page with the browser’s own APIs.</Card>
                <Card to="micro-frontend-guide" color="violet">Combine independent components on a single route.</Card>
            </div>
        </Section>
        <Section id="how-it-works" title="How Orbit works">
            <p>Orbit turns each default export in <code>pages/</code> into a browser script and a Go constant. Your HTTP handler chooses which page to render and what data to send.</p>
            <Code lang="go" file="main.go">{`app.HandleFunc("/", func(c *orbitgen.Request) {
    c.RenderPage(orbitgen.HelloPage, map[string]string{"name": "Ada"})
})`}</Code>
            <p>Orbit serializes the data as JSON. A React component receives it as props, and a vanilla JavaScript function receives it as its first argument. Follow the <a href="./quickstart.html">quickstart</a> to run this handler.</p>
        </Section>
        <Section id="reference" title="Reference">
            <div className="cards">
                <Card to="api-commands" color="violet">Look up commands, flags, and default paths.</Card>
                <Card to="go-api" color="blue">Explore the generated package and request methods.</Card>
                <Card to="troubleshooting" color="amber">Diagnose build, reload, and rendering issues.</Card>
            </div>
        </Section>
    </Layout>
)

export default IndexPage
