import Layout from '../components/layout'
import { Code, Note, Section, Table } from '../components/content'
import { repository } from '../components/navigation'

const Deployment = () => (
    <Layout id="deployment" description="Choose a Go server, a static HTML export, or a standalone single-page app. Each produces a different set of files.">
        <Section id="choose" title="Choose an output">
            <Table headings={['Command', 'Use it when']} rows={[
                ['orbit build', 'Your Go handlers choose pages or provide request-specific data.'],
                ['orbit deploy', 'You want pre-rendered React pages on a static host.'],
                ['orbit build --spa_entry_path', 'One frontend entry runs in the browser without a generated Go package.'],
            ]} />
        </Section>
        <Section id="go" title="Ship a Go application">
            <p>Build from the module root. Generate the package before compiling the server so that Go sees the latest page constants and asset versions.</p>
            <Code>{`orbit build --package_name=orbitgen
go build -o server .
./server`}</Code>
            <p>Ship the binary and <code>.orbit/dist/</code> together. Include <code>public/index.html</code> if you use a custom template. Preserve their paths relative to the process working directory.</p>
            <p>Production scripts use versioned URLs under <code>/p/</code> and immutable cache headers. Deploy the generated code and its assets from the same build. For React SSR, follow the <a href="./experimental.html#build">additional runtime requirements</a>.</p>
        </Section>
        <Section id="static" title="Export static HTML">
            <p>Orbit uses the <a href="./experimental.html#dependencies">Node.js renderer</a> during export. Give each static React page a default component with no parameters. Its filename determines the output filename.</p>
            <Code lang="jsx" file="pages/index.jsx">{`const Home = () => {
    return <h1>Welcome aboard</h1>
}

export default Home`}</Code>
            <Code>orbit deploy --static_out_dir=./site</Code>
            <p>Open <code>site/index.html</code>. The output contains the rendered markup and imported CSS. Upload the directory to a static host. This documentation uses the same command.</p>
            <Note>Orbit skips pages that require props and vanilla scripts during export. Static pages have no hydration script. Include any images, fonts, or external stylesheets referenced by the template in the published directory.</Note>
        </Section>
        <Section id="spa" title="Build a standalone SPA">
            <p>Use the same <code>pages/index.jsx</code> or another entry that manages its own state in the browser.</p>
            <Code>orbit build --spa_entry_path=pages/index.jsx --spa_out_dir=./dist</Code>
            <p>Serve the resulting <code>index.html</code> and JavaScript bundle together. This mode skips Go package generation and loads imported CSS from the script. If you use client-side routing, configure your host to serve <code>index.html</code> for application paths.</p>
            <p>Try the <a href={repository + '/tree/master/examples/spa'}>standalone example</a> for a React page that displays the browser’s local time.</p>
        </Section>
    </Layout>
)

export default Deployment
