import { Children } from 'react'
import {
    ArrowLeft, ArrowRight, ArrowUpRight, ChevronDown, ChevronRight, Github,
    List, Menu, Moon, Search, Sun, X,
} from 'lucide-react'
import { groups, pages, repository } from './navigation'

function Header() {
    return (
        <header className="topbar">
            <div className="top-inner">
                <button className="icon-button menu-trigger" aria-label="Open navigation" aria-controls="sidebar" aria-expanded="false">
                    <Menu className="open-menu" /><X className="close-menu" />
                </button>
                <div className="branding">
                    <a href="./index.html" className="brand" aria-label="Orbit documentation home">Orbit</a>
                    <a href="./changes.html" className="version" title="View changelog">v0.21.1</a>
                </div>
                <button className="search-trigger" aria-haspopup="dialog" aria-label="Search documentation">
                    <Search /><span>Search documentation</span><kbd>Ctrl K</kbd>
                </button>
                <div className="tools">
                    <a href={repository} className="github" aria-label="Orbit on GitHub">
                        <Github /><span>GitHub</span><ArrowUpRight />
                    </a>
                    <button className="icon-button theme" aria-label="Switch color theme">
                        <Moon className="moon" /><Sun className="sun" />
                    </button>
                </div>
            </div>
        </header>
    )
}

function SearchDialog() {
    return (
        <dialog id="search" aria-label="Search documentation">
            <div className="query">
                <Search />
                <input type="search" aria-label="Search docs" placeholder="Search the docs…" autoComplete="off" />
                <button className="icon-button close-search" aria-label="Close search"><X /></button>
            </div>
            <div className="result-count" role="status" />
            <nav aria-label="Search results" className="results" />
            <footer><kbd>↑</kbd><kbd>↓</kbd> Select <kbd>Enter</kbd> Open <kbd>Esc</kbd> Close</footer>
        </dialog>
    )
}

function Sidebar({ current }) {
    return (
        <aside id="sidebar">
            <nav aria-label="Documentation">
                {groups.map(({ title, items }) => (
                    <div key={title} className="nav-group">
                        <div className="nav-heading">{title}</div>
                        {items.map(([id, label, Icon]) => (
                            <a key={id} href={'./' + id + '.html'} aria-current={id === current ? 'page' : undefined}>
                                <Icon aria-hidden="true" />{label}
                            </a>
                        ))}
                    </div>
                ))}
            </nav>
        </aside>
    )
}

function Outline({ children }) {
    const sections = Children.toArray(children).filter(child => child.props?.id && child.props.title)
    return (
        <details className="outline" open>
            <summary><List /> On this page <ChevronDown /></summary>
            <nav aria-label="On this page">
                {sections.map(({ props }) => <a key={props.id} href={'#' + props.id}>{props.title}</a>)}
            </nav>
        </details>
    )
}

function Pager({ index }) {
    const prev = pages[index - 1]
    const next = pages[index + 1]
    return (
        <nav className="pager" aria-label="Previous and next pages">
            {prev && <a href={prev.href}><small>Previous</small><ArrowLeft />{prev.title}</a>}
            {next && <a href={next.href} rel="next"><small>Next</small>{next.title}<ArrowRight /></a>}
        </nav>
    )
}

export default function Layout({ id, title, description, children }) {
    const index = pages.findIndex(page => page.id === id)
    const page = pages[index]
    const home = id === 'index'
    return (
        <>
            <a href="#content" className="skip">Skip to content</a>
            <Header />
            <div className="shell">
                <Sidebar current={id} />
                <div className="scrim" />
                <main id="content" className={home ? 'overview' : 'guide'} data-title={title || page.title} data-description={description}>
                    {!home && (
                        <>
                            <header className="page-title">
                                <div className="crumbs"><a href="./index.html">Docs</a><ChevronRight />{page.group}</div>
                                <h1>{title || page.title}</h1>
                                <p>{description}</p>
                            </header>
                            <Outline>{children}</Outline>
                        </>
                    )}
                    <article>
                        {children}
                        {!home && <Pager index={index} />}
                    </article>
                    <footer className="page-footer">
                        <span>Built with <a href="./index.html">Orbit</a></span>
                        <a href={repository + '/blob/master/web/pages/' + id + '.jsx'}>Page source <ArrowUpRight /></a>
                    </footer>
                </main>
            </div>
            <SearchDialog />
        </>
    )
}
