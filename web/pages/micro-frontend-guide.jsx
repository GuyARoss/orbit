import Layout from '../components/layout'
import { Code, Note, Section } from '../components/content'
import { repository } from '../components/navigation'

const MicrofrontendGuide = () => (
    <Layout id="micro-frontend-guide" description="Serve a React greeting and a vanilla JavaScript control together. Both receive the same data from a single Go handler.">
        <Section id="pages" title="Create two entry points">
            <p>Start with the <a href="./quickstart.html">quickstart</a>. Keep the React page and add a vanilla function. Each default export gets a separate browser bundle and a Go constant.</p>
            <Code lang="jsx" file="pages/hello.jsx">{`const Hello = ({ name }) => {
    return <h1>Welcome aboard, {name}!</h1>
}

export default Hello`}</Code>
            <Code lang="javascript" file="pages/status.js">{`const Status = ({ name, role }) => {
    const button = document.getElementById("status")
    button.textContent = "Show role"
    button.onclick = () => {
        button.textContent = name + " is the " + role
    }
}

export default Status`}</Code>
        </Section>
        <Section id="template" title="Give each page its own DOM">
            <p>Orbit creates a separate mount point for each React page. Supply the button that the vanilla script expects. Create the <code>public/</code> directory if it doesn’t exist.</p>
            <Code lang="markup" file="public/index.html">{`<!doctype html>
<html>
<head><title>Crew</title></head>
<body>
    <button id="status" type="button"></button>
</body>
</html>`}</Code>
            <p>The vanilla function runs on window load. Keep its DOM changes outside React’s mount point so a React update won’t replace them.</p>
        </Section>
        <Section id="render" title="Render both pages">
            <p>Replace the root handler in <code>main.go</code> with this one. <code>RenderPages</code> takes the shared data first, followed by one or more page constants.</p>
            <Code lang="go">{`app.HandleFunc("/", func(c *orbitgen.Request) {
    props := map[string]string{"name": "Ada", "role": "pilot"}
    c.RenderPages(props, orbitgen.HelloPage, orbitgen.StatusPage)
})`}</Code>
            <Code>orbit dev --package_name=orbitgen --app_entry=.</Code>
            <p>Open <a href="http://localhost:3030">localhost:3030</a>. The heading greets Ada. Click <strong>Show role</strong> to see <strong>Ada is the pilot</strong>.</p>
            <Note>Each page can read all the shared props. To give two components different versions of a value, use distinct keys or nested objects.</Note>
        </Section>
        <Section id="styles" title="Keep styles independent">
            <p>Use <a href="./styling.html">CSS modules</a> for component-specific styles. If both controls use a class called <code>title</code>, import it from separate files to keep their rules independent.</p>
            <p>The <a href={repository + '/tree/master/examples/micro-frontend'}>micro-frontend example</a> takes this pattern further with four page entries and one handler.</p>
        </Section>
    </Layout>
)

export default MicrofrontendGuide
