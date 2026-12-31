import {
    BookOpen, Rocket, FolderTree, RefreshCw, Atom, FileCode2, Route, Palette,
    Layers, Server, CloudUpload, Terminal, Braces, LifeBuoy, History,
} from 'lucide-react'

export const repository = 'https://github.com/GuyARoss/orbit'

export const groups = [
    {
        title: 'Getting started',
        items: [
            ['index', 'Introduction', BookOpen],
            ['quickstart', 'Quickstart', Rocket],
            ['project-structure', 'Project structure', FolderTree],
            ['development', 'Development', RefreshCw],
        ],
    },
    {
        title: 'Guides',
        items: [
            ['react-guide', 'React', Atom],
            ['javascript', 'Vanilla JavaScript', FileCode2],
            ['routing', 'Routing and data', Route],
            ['styling', 'CSS modules', Palette],
            ['micro-frontend-guide', 'Micro-frontends', Layers],
            ['experimental', 'Server rendering', Server],
            ['deployment', 'Deployment', CloudUpload],
        ],
    },
    {
        title: 'Reference',
        items: [
            ['api-commands', 'CLI reference', Terminal],
            ['go-api', 'Go API', Braces],
            ['troubleshooting', 'Troubleshooting', LifeBuoy],
            ['changes', 'Changelog', History],
        ],
    },
]

export const pages = groups.flatMap(group => group.items.map(([id, title, icon]) => ({
    id, title, icon, group: group.title, href: './' + id + '.html',
})))
