import Layout from '../components/layout'
import { Code, Note, Section } from '../components/content'

const ServerRendering = () => (
    <Layout id="experimental" description="Render React on the server, then let the browser attach event handlers to the initial HTML.">
        <Note>React server-side rendering (SSR) is experimental. The default React build renders in the browser. You can use it without running Node.js on your server.</Note>
        <Section id="dependencies" title="Install the renderer">
            <p>Start with the <a href="./quickstart.html">React app</a> and install the Node.js packages that the renderer uses to communicate with Go.</p>
            <Code>npm install @grpc/grpc-js@1 @grpc/proto-loader@0.7</Code>
            <p>For an empty project, <code>orbit init --experimental=ssr</code> installs React and these packages together. It writes a new <code>package.json</code>, so use the npm command above for existing projects.</p>
        </Section>
        <Section id="build" title="Build and run">
            <p>Generate the package first. The generated Go code imports gRPC and Protocol Buffers, so run <code>go mod tidy</code> after generation.</p>
            <Code>{`orbit build --experimental=ssr --package_name=orbitgen
go mod tidy
go run .`}</Code>
            <p>When the application calls <code>orbitgen.New()</code>, it starts a Node.js renderer on <code>127.0.0.1:3024</code>. Leave that port free. Launch the app from the directory containing <code>.orbit/</code> and the required Node modules.</p>
            <p>View the response source for the quickstart page and look for the greeting inside the heading. Try the <a href="./react-guide.html#component">counter</a> to verify the page also responds to clicks after hydration.</p>
        </Section>
        <Section id="props" title="Choose when to render">
            <p>A page with a props argument is rendered per request. The browser hydrates the HTML with the same data. Keep the initial render consistent in both environments. Access browser-only APIs such as <code>window</code> inside event handlers or effects.</p>
            <p>In a production SSR build, a React page with no parameters is eligible for pre-rendering when the app starts. Orbit serves that saved HTML without a client script. Use a props argument for an interactive page, even when its initial data is empty.</p>
            <Code lang="jsx" file="pages/about.jsx">{`// orbit:route /about
const About = () => {
    return <h1>About the mission</h1>
}

export default About`}</Code>
            <p>To generate HTML files ahead of time for a static host, use <a href="./deployment.html#static">orbit deploy</a>.</p>
        </Section>
        <Section id="development" title="Develop with SSR">
            <Code>orbit dev --experimental=ssr --package_name=orbitgen --app_entry=.</Code>
            <p>Development keeps the browser scripts active for live reload. If a change to server-side component code doesn’t appear in the initial HTML, restart the app to reload the Node renderer.</p>
            <p>Keep the full <code>.orbit/</code> folder with your app for deployment. It contains the renderer, protocol definition, scripts, and <a href="./styling.html#output">per-page CSS</a>.</p>
        </Section>
    </Layout>
)

export default ServerRendering
