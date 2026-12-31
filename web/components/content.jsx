import { ArrowRight, Check, Copy, FileCode2, Hash, Info, TriangleAlert } from 'lucide-react'
import Prism from 'prismjs'
import 'prismjs/components/prism-go'
import 'prismjs/components/prism-bash'
import 'prismjs/components/prism-jsx'
import 'prismjs/components/prism-typescript'
import 'prismjs/components/prism-tsx'
import { pages } from './navigation'

export function Section({ id, title, children }) {
    return (
        <section id={id}>
            <h2><a href={'#' + id}>{title}<Hash aria-hidden="true" /></a></h2>
            {children}
        </section>
    )
}

export function Code({ lang = 'bash', file, children }) {
    const html = lang === 'text' ? null : Prism.highlight(children, Prism.languages[lang], lang)
    return (
        <div className={'snippet' + (file ? ' has-file' : '')}>
            {file && <div className="filename"><FileCode2 />{file}</div>}
            <button className="copy icon-button" aria-label="Copy code" title="Copy code">
                <Copy /><Check /><span role="status" />
            </button>
            <pre tabIndex="0">
                {html ? <code dangerouslySetInnerHTML={{ __html: html }} /> : <code>{children}</code>}
            </pre>
        </div>
    )
}

export function Note({ warning, children }) {
    return (
        <div role="note" className={'note' + (warning ? ' warning' : '')}>
            {warning ? <TriangleAlert aria-label="Warning" /> : <Info aria-label="Note" />}
            <div>{children}</div>
        </div>
    )
}

export function Table({ headings, rows }) {
    return (
        <div className="table-wrap" tabIndex="0">
            <table>
                <thead><tr>{headings.map(h => <th key={h} scope="col">{h}</th>)}</tr></thead>
                <tbody>
                    {rows.map(([name, ...cells]) => (
                        <tr key={name}>
                            <th scope="row"><code>{name}</code></th>
                            {cells.map((value, i) => <td key={i}>{value}</td>)}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    )
}

export function Card({ to, color, children }) {
    const { icon: Icon, href, title } = pages.find(p => p.id === to)
    return (
        <a className={'card ' + color} href={href}>
            <span className="tile"><Icon /></span><ArrowRight className="card-arrow" />
            <h3>{title}</h3>
            <p>{children}</p>
        </a>
    )
}
