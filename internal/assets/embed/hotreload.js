// The Go app chooses its own port. Probe the browser's origin after a
// restart so a slow startup doesn't leave the tab on a connection error.
async function reloadAfterRestart() {
    for (let attempt = 0; attempt < 100; attempt++) {
        await new Promise(resolve => setTimeout(resolve, 100))
        try {
            await fetch("/p/hotreload.js", { method: "HEAD", cache: "no-store" })
            window.location.reload()
            return
        } catch {
            // The process has started and is still opening its listener.
        }
    }
    attachNoticeFrame("Go app did not respond after restarting. Check the terminal.", 2, "server")
}

// A micro-frontend can contain several blocking scripts. Wait until all of
// their tags have been parsed before reporting the active bundles to Orbit.
function initHotReload() {
    const primaryKeys = Array.from(document.querySelectorAll("script.orbit_bk"), script =>
        script.src.split("/").pop().split(".")[0]
    )
    const debug = JSON.parse(document.getElementById("debug_data").textContent)
    const socket = new WebSocket(`ws://localhost:${debug.hotReloadPort}/ws`)

    socket.onopen = () => {
        socket.send(JSON.stringify({ operation: "pages", value: primaryKeys }))
    }

    socket.onmessage = event => {
        const incoming = JSON.parse(event.data)
        switch (incoming.operation) {
            case "restart":
                reloadAfterRestart()
                break
            case "reload":
                window.location.reload()
                break
            case "logger": {
                const [logLevel, message] = incoming.value
                attachNoticeFrame(message, logLevel, "compiler")
                break
            }
        }
    }
}

if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", initHotReload, { once: true })
} else {
    initHotReload()
}

const globalNotices = []

window.onerror = function(error) {
    attachNoticeFrame(error, 2)
};

function attachNoticeFrame(message, logLevel=2, origin='client') {
    if (!!message) {
        globalNotices.push({ message, logLevel, origin })
    }
    
    if (globalNotices.length === 1) {
        document.body.insertAdjacentHTML('beforeend', renderNoticeFrame({
            stack: globalNotices,
            logLevel,
            origin,
        }))
    } else {
        document.getElementById('orbit-notice-frame').innerHTML = renderNoticeFrame({
            stack: globalNotices,
            noParent: true,
            logLevel,
            origin,
        })
    }
}

let currentNoticeIdx = 0
function decrementFrameIndex() {
    if (currentNoticeIdx <= 0) {
        return
    }
    currentNoticeIdx -= 1
    attachNoticeFrame(undefined)
}

function incrementFrameIndex() {
    if (currentNoticeIdx >= globalNotices.length - 1) {
        return
    }
    currentNoticeIdx +=1
    attachNoticeFrame(undefined)
}

function closeNoticeFrame() {
    document.getElementById('orbit-notice-container').innerHTML = ""
}

function renderNoticeFrame({
    stack,
    noParent=false,
}) {        
    const { message, logLevel, origin } = stack[currentNoticeIdx]

    const escaped = document.createElement("span")
    escaped.textContent = message

    const logStr = ({
        [0]: 'Info',
        [1]: 'Warning',
        [2]: 'Error',
    })[logLevel]

    const body = `
    <div>
        <div style="display: flex;">
            <div style="margin-right: 15px;">
                <button onclick="decrementFrameIndex()">Back</button>
                <button onclick="incrementFrameIndex()">Next</button>
            </div>
            <div>
                ${currentNoticeIdx + 1} of ${stack.length} unhandled notices
            </div>
        </div>
        <div style="
            margin-top: 10px;
            font-size: 1.3rem;
            text-transform: capitalize;
        ">
            ${logStr} - ${origin}
        </div>
        <div style="
            margin-top: 20px;
        ">
            ${escaped.innerHTML}
        </div>
    </div>
    `
    
    if(noParent) {
        return body
    }

    const color = ({
        [0]: '#336fcc',
        [1]: '#d6a828',
        [2]: '#e54e4e'
    })[logLevel]

    return `
    <div id="orbit-notice-container">
        <div onclick="closeNoticeFrame()" style="position: absolute; top: 0; left:0; width: 100vw; height: 100vh; background: #ababab8a;">
        </div>

        <div id="orbit-notice-frame" style="
            position: absolute;
            top: 0;
            width: 500px;
            height: fit-content;
            left: 0;
            right: 0;
            margin-left: auto;
            margin-right: auto;
            padding: 20px;
            margin-top: 10%;
            box-shadow: 0px 4px 19px #d5d5d596;
            border-top: solid ${color} 5px;
            border-radius: 10px;
            background: white;
        ">        
            ${body}
        </div>
    </div>    
    `
}