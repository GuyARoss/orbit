import Layout from '../components/layout'
import { Code, Note, Section } from '../components/content'

const Routing = () => (
    <Layout id="routing" description="Read a value from the URL, send typed data to the browser, or give a page its own route.">
        <Section id="slugs" title="Capture a path segment">
            <p>In the <a href="./quickstart.html#handler">quickstart handler</a>, add a route before calling <code>app.Serve()</code>. Braces identify the part of the path that Orbit should put in <code>c.Slugs</code>.</p>
            <Code lang="go">{`app.HandleFunc("/hello/{name}", func(c *orbitgen.Request) {
    props := map[string]string{"name": c.Slugs["name"]}
    c.RenderPage(orbitgen.HelloPage, props)
})`}</Code>
            <p>Visit <a href="http://localhost:3030/hello/Maya">/hello/Maya</a> to see <strong>Hello, Maya!</strong> Orbit registers the prefix before the first placeholder and reads segments by position. Validate any additional segments you depend on in the handler.</p>
        </Section>
        <Section id="data" title="Shape the response">
            <p>Pass a map or a struct with exported fields. Use JSON tags to match the property names your component expects.</p>
            <Code lang="go">{`type Greeting struct {
    Name string ` + '`json:"name"`' + `
}

app.HandleFunc("/welcome", func(c *orbitgen.Request) {
    c.Response.Header().Set("Cache-Control", "private")
    c.RenderPage(orbitgen.HelloPage, Greeting{Name: "Ada"})
})`}</Code>
            <p>Use <code>c.Request</code> to read headers, cookies, and query parameters. Set any response headers before rendering. Rendering writes the response, so return immediately after handling an error.</p>
        </Section>
        <Section id="declaration" title="Declare a route in the page">
            <p>For a fixed path, put a route comment on its own line in the source file. Orbit registers the route when you call <code>app.Serve()</code>.</p>
            <Code lang="jsx" file="pages/crew.jsx">{`// orbit:route /crew
const Crew = ({ name }) => {
    return <p>Crew member: {name}</p>
}

export default Crew`}</Code>
            <p>Provide the data with <code>SetPageProps</code> before starting the HTTP server. Orbit calls the function for each request. With no callback, the page receives an empty object.</p>
            <Code lang="go">{`err = app.SetPageProps(orbitgen.CrewPage, func() map[string]interface{} {
    return map[string]interface{}{"name": "Ada"}
})
if err != nil {
    log.Fatal(err)
}`}</Code>
            <Note>Register each path once. If a page declares <code>/crew</code>, an additional Go handler for that path conflicts with it. Choose <code>HandleFunc</code> when you need to inspect the request.</Note>
        </Section>
        <Section id="assets" title="Serve additional files">
            <p>Orbit uses <code>/p/</code> for its bundles. Mount your images or downloads under a separate prefix on the returned mux.</p>
            <Code lang="go">{`mux := app.Serve()
images := http.FileServer(http.Dir("./images"))
mux.Handle("/images/", http.StripPrefix("/images/", images))
log.Fatal(http.ListenAndServe(":3030", mux))`}</Code>
        </Section>
    </Layout>
)

export default Routing
