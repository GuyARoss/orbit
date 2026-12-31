import Layout from '../components/layout'
import { Code, Section, Table } from '../components/content'

const Styling = () => (
    <Layout id="styling" description="Import a stylesheet from a page and keep class names local, even when several components share a document.">
        <Section id="module" title="Create a CSS module">
            <p>Add a file beside the <a href="./quickstart.html#page">greeting component</a>. Orbit treats imported <code>.css</code> files as CSS modules, so a special filename suffix is optional.</p>
            <Code lang="css" file="pages/hello.css">{`.title {
    color: #6041c9;
    font-size: 2.5rem;
    letter-spacing: -0.04em;
}`}</Code>
            <p>Import the class map and read the property that matches the selector.</p>
            <Code lang="jsx" file="pages/hello.jsx">{`import styles from "./hello.css"

const Hello = ({ name }) => {
    return <h1 className={styles.title}>Hello, {name}!</h1>
}

export default Hello`}</Code>
            <p>For a vanilla page, assign <code>styles.title</code> to the element’s <code>className</code> property. In development, change the color and save to refresh the page.</p>
        </Section>
        <Section id="scope" title="Share or isolate styles">
            <p>Orbit scopes local names by the stylesheet’s project-relative path. Two files named <code>styles.css</code> in different folders can both declare <code>.title</code>. Import the same file from both components when you want them to share the class.</p>
            <p>Type selectors like <code>body</code> apply to the whole document. Use <code>:global()</code> to target a class you set directly in the shared template.</p>
            <Code lang="css">{`:global(.site-header) {
    padding: 1rem;
}`}</Code>
        </Section>
        <Section id="output" title="Where the CSS goes">
            <Table headings={['Build', 'How the browser receives styles']} rows={[
                ['Client or SPA', 'The page script appends a style element before rendering the page.'],
                ['React SSR', 'Orbit reads the matching .css file from .orbit/dist and inlines it in the HTML head before hydration. Ship the folder with your app.'],
                ['orbit deploy', 'Each exported HTML file includes its own styles and works with JavaScript disabled.'],
            ]} />
            <p>Stylesheets referenced by a <code>link</code> in <code>public/index.html</code> remain external. <a href="./routing.html#assets">Serve them explicitly</a> or copy them to your static host.</p>
        </Section>
    </Layout>
)

export default Styling
