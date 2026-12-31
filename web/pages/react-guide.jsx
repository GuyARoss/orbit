import Layout from '../components/layout'
import { Code, Note, Section } from '../components/content'
import { repository } from '../components/navigation'

const ReactGuide = () => (
    <Layout id="react-guide" title="React" description="Render a component with Go data and add an interactive counter that runs entirely in the browser.">
        <Section id="setup" title="Set up React">
            <p>Start with the <a href="./quickstart.html">quickstart</a> or adapt the <a href={repository + '/tree/master/examples/basic-react'}>basic React example</a>. This guide assumes a Go module with a <code>pages/</code> directory and the generated package name <code>orbitgen</code>.</p>
            <p>For an existing frontend, install the versions the generated renderer uses. The client entry calls <code>ReactDOM.render</code> and imports the automatic JSX runtime.</p>
            <Code>npm install react@16.14.0 react-dom@16.14.0</Code>
        </Section>
        <Section id="component" title="Create a component">
            <p>Replace the greeting from the quickstart. Keep the export name so the Go constant stays the same. The counter starts at zero each time the page loads.</p>
            <Code lang="jsx" file="pages/hello.jsx">{`import { useState } from "react"

const Hello = ({ name }) => {
    const [count, setCount] = useState(0)

    return (
        <main>
            <h1>Hello, {name}!</h1>
            <button onClick={() => setCount(count + 1)}>
                Clicks: {count}
            </button>
        </main>
    )
}

export default Hello`}</Code>
            <p>Orbit creates the React mount point. You can import components from outside <code>pages/</code> without creating additional Go page constants.</p>
        </Section>
        <Section id="props" title="Pass props from Go">
            <p>Replace the <code>app.HandleFunc</code> call in <code>main.go</code>. The handler takes the name from the query string and supplies a fallback.</p>
            <Code lang="go">{`app.HandleFunc("/", func(c *orbitgen.Request) {
    name := c.Request.URL.Query().Get("name")
    if name == "" {
        name = "Ada"
    }
    c.RenderPage(orbitgen.HelloPage, map[string]string{"name": name})
})`}</Code>
            <Code>orbit dev --package_name=orbitgen --app_entry=.</Code>
            <p>Visit <a href="http://localhost:3030/?name=Sam">localhost:3030/?name=Sam</a>. Click the button a few times. The name comes from the HTTP request, while React keeps the count until the next reload.</p>
            <Note>Orbit writes props to the page’s JSON manifest. Only pass fields you want the visitor to see.</Note>
        </Section>
        <Section id="typescript" title="Use TypeScript">
            <p>Rename <code>hello.jsx</code> to <code>hello.tsx</code> and type the props. Keep one copy of the page so the export name stays unique.</p>
            <Code lang="tsx" file="pages/hello.tsx">{`type Greeting = { name: string }

const Hello = ({ name }: Greeting) => {
    return <h1>Hello, {name}!</h1>
}

export default Hello`}</Code>
            <p>Orbit uses esbuild to strip types and compile JSX. Run your project’s type checker separately. For a server-rendered first response, see <a href="./experimental.html">server rendering</a>.</p>
        </Section>
    </Layout>
)

export default ReactGuide
