import Layout from '../components/layout'
import { Section } from '../components/content'
import { repository } from '../components/navigation'

const releases = [
    ['0.28.0', 'December 30, 2026', 'Bundling with esbuild, Go server restarts, TypeScript support, standalone SPAs, page routes, and CSS fixes.'],
    ['0.21.0', 'February 23, 2023', 'React hydration, page names for anonymous default exports, and browser error reporting.'],
    ['0.16.0', 'July 19, 2022', 'Faster development startup, index file imports, and isolated React mount points.'],
    ['0.10.0', 'May 17, 2022', 'Static HTML export with orbit deploy and improvements to the development cache.'],
    ['0.7.1', 'April 9, 2022', 'Windows compatibility fixes.'],
    ['0.7.0', 'April 8, 2022', 'Experimental React SSR, dependency graphs, and vanilla JavaScript micro-frontends.'],
    ['0.3.6', 'March 20, 2022', 'Route parsing fixes and detection of new pages during development.'],
    ['0.3.2', 'March 13, 2022', 'Fixes for cached URLs and rapid file edits.'],
    ['0.3.0', 'March 11, 2022', 'Browser reloads during development.'],
    ['0.2.0', 'March 8, 2022', 'Initial release.'],
]

const Changes = () => (
    <Layout id="changes" description="Browse enhancements and bug fixes by Orbit version.">
        <Section id="history" title="Release history">
            <p>See the <a href={repository + '/blob/master/CHANGELOG.md'}>full changelog</a> for issue links and the complete list of fixes.</p>
            {releases.map(([version, date, detail]) => (
                <div key={version} className="release">
                    <h3>v{version} <small>{date}</small></h3>
                    <p>{detail}</p>
                </div>
            ))}
        </Section>
    </Layout>
)

export default Changes
