// The pages, code samples and search index are built ahead of time by Orbit.
const $ = selector => document.querySelector(selector)
const theme = $('.theme')
const root = document.documentElement
function setTheme(mode) {
    root.dataset.theme = mode
    const label = 'Switch to ' + (mode === 'dark' ? 'light' : 'dark') + ' mode'
    theme.title = label
    theme.setAttribute('aria-label', label)
}
setTheme(root.dataset.theme || 'light')
theme.addEventListener('click', () => {
    setTheme(root.dataset.theme === 'dark' ? 'light' : 'dark')
    try { localStorage.setItem('orbit-theme', root.dataset.theme) } catch {}
})

const menu = $('.menu-trigger')
const narrow = matchMedia('(max-width: 880px)')
function toggleMenu(open) {
    document.body.classList.toggle('menu-open', open)
    menu.setAttribute('aria-expanded', open)
    menu.setAttribute('aria-label', open ? 'Close navigation' : 'Open navigation')
    $('main').inert = open
    if (open) $('#sidebar a[aria-current]').focus()
}
menu.addEventListener('click', () => toggleMenu(!document.body.classList.contains('menu-open')))
$('.scrim').addEventListener('click', () => toggleMenu(false))
narrow.addEventListener('change', () => toggleMenu(false))
if (!narrow.matches) {
    const active = $('#sidebar a[aria-current]')
    if (active.getBoundingClientRect().bottom > innerHeight) {
        $('#sidebar').scrollTop = active.offsetTop - innerHeight / 2
    }
}

const outline = $('.outline')
if (outline) {
    const compact = matchMedia('(max-width: 1199px)')
    outline.open = !compact.matches
    compact.addEventListener('change', () => { outline.open = !compact.matches })
    const links = [...outline.querySelectorAll('a')]
    const sections = links.map(link => document.getElementById(link.hash.slice(1)))
    function markSection() {
        let active = 0
        sections.forEach((section, i) => {
            if (section.getBoundingClientRect().top <= 130) active = i
        })
        if (innerHeight + scrollY >= root.scrollHeight - 2) active = links.length - 1
        links.forEach((link, i) => {
            if (i === active) link.setAttribute('aria-current', 'location')
            else link.removeAttribute('aria-current')
        })
    }
    markSection()
    addEventListener('scroll', markSection, { passive: true })
    outline.addEventListener('click', event => {
        if (compact.matches && event.target.closest('a')) outline.open = false
    })
}

document.querySelectorAll('.copy').forEach(button => {
    let timer
    button.addEventListener('click', async () => {
        const code = button.parentElement.querySelector('code')
        const status = button.querySelector('span')
        clearTimeout(timer)
        let copied = false
        try {
            await navigator.clipboard.writeText(code.textContent)
            copied = true
        } catch {
            const selection = getSelection()
            selection.selectAllChildren(code)
            copied = document.execCommand('copy')
            if (copied) selection.removeAllRanges()
        }
        button.classList.toggle('done', copied)
        status.textContent = copied ? 'Copied!' : 'Code selected'
        timer = setTimeout(() => {
            button.classList.remove('done')
            status.textContent = ''
        }, 1800)
    })
})

const dialog = $('#search')
const input = $('#search input')
const results = $('.results')
const trigger = $('.search-trigger')
if (/Mac|iPhone|iPad/.test(navigator.platform)) $('.search-trigger kbd').textContent = '⌘ K'
let selected = 0

function selectResult(index) {
    const items = results.children
    if (!items.length) return
    items[selected]?.removeAttribute('aria-current')
    selected = (index + items.length) % items.length
    items[selected].setAttribute('aria-current', 'true')
    items[selected].scrollIntoView({ block: 'nearest' })
    input.setAttribute('aria-activedescendant', items[selected].id)
}

function search() {
    const query = input.value.trim().toLowerCase()
    const terms = query.split(/\s+/)
    const matches = []
    for (const [url, title, section, text] of window.orbitDocs) {
        if (!query) {
            if (!section) matches.push({ url, title, section })
            continue
        }
        const label = (title + ' ' + section).toLowerCase()
        const body = text.toLowerCase()
        if (!terms.every(term => label.includes(term) || body.includes(term))) continue
        const score = terms.reduce((total, term) => total + (label.includes(term) ? 10 : 1), 0)
        matches.push({ url, title, section, score: score + (label.includes(query) ? 6 : 0) })
    }
    if (query) matches.sort((a, b) => b.score - a.score)
    results.replaceChildren()
    input.removeAttribute('aria-activedescendant')
    $('.result-count').textContent = !query ? 'All pages' : matches.length ?
        matches.length + (matches.length === 1 ? ' result' : ' results') : 'No matches. Try a command, flag, or page title.'
    matches.forEach(({ url, title, section }, i) => {
        const link = document.createElement('a')
        link.href = url
        link.id = 'result-' + i
        link.textContent = section || title
        if (section) {
            const parent = document.createElement('small')
            parent.textContent = title
            link.append(parent)
        }
        results.append(link)
    })
    selectResult(0)
}
function openSearch() {
    toggleMenu(false)
    input.value = ''
    dialog.showModal()
    search()
    input.focus()
}
trigger.addEventListener('click', openSearch)
$('.close-search').addEventListener('click', () => dialog.close())
dialog.addEventListener('click', event => {
    if (event.target === dialog || event.target.closest('.results a')) dialog.close()
})
input.addEventListener('input', search)
input.addEventListener('keydown', event => {
    if (event.key === 'Escape') {
        event.preventDefault()
        dialog.close()
    } else if (['ArrowDown', 'ArrowUp'].includes(event.key)) {
        event.preventDefault()
        selectResult(selected + (event.key === 'ArrowDown' ? 1 : -1))
    } else if (event.key === 'Enter') {
        results.children[selected]?.click()
    }
})
document.addEventListener('keydown', event => {
    if (event.key === 'Escape' && document.body.classList.contains('menu-open')) {
        toggleMenu(false)
        menu.focus()
    }
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k' ||
        (event.key === '/' && !dialog.open && !event.ctrlKey && !event.metaKey)) {
        event.preventDefault()
        if (dialog.open) input.focus()
        else openSearch()
    }
})
