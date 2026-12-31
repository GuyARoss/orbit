window.orbitDocs = [
  [
    "./api-commands.html",
    "CLI reference",
    "",
    "Find a command, check its defaults, and see which paths Orbit reads and writes."
  ],
  [
    "./api-commands.html#base-flags",
    "CLI reference",
    "Project paths",
    "Run commands from the project root. Paths are relative to your working directory. To see the flags supported by your installed CLI, run orbit help or orbit dev --help. Flag Default Purpose --app_dir ./ Frontend root containing pages/. --package_name orbit Directory and package name for generated Go files. --out_dir ./ Parent of the generated package. Also the project directory for init. --public_path ./public/index.html Optional HTML template for the shared head and body. --node_modules_dir ./node_modules Additional package search path for esbuild. --experimental Off Enable optional features such as ssr. Setting --app_dir leaves the other paths unchanged. See the split project example."
  ],
  [
    "./api-commands.html#init",
    "CLI reference",
    "orbit init",
    "Initialize a new frontend. The prompts collect package metadata and Orbit runs npm install for React, React DOM, and React Router. Create your own pages/ directory, Go module, and server entry. orbit init --package_name=orbitgen This command writes package.json. In an existing project, keep your manifest and install the dependencies yourself."
  ],
  [
    "./api-commands.html#dev",
    "CLI reference",
    "orbit dev",
    "Build once in development mode, watch the frontend, and refresh the browser. Add --app_entry to manage the Go server. orbit dev --package_name=orbitgen --app_entry=. Flag Default Purpose --app_entry Unset Go file or main package to build and restart. Use main.go, . or ./cmd/server. --hot_reload_port 3005 Local browser reload WebSocket port. --timeout 500 ms Delay after the last filesystem event before processing an edit. --same_file_timeout 500 ms Minimum interval between rebuilds triggered by the same file. Supply times as integer milliseconds, for example --timeout=200. Open your Go server’s HTTP address in the browser."
  ],
  [
    "./api-commands.html#build",
    "CLI reference",
    "orbit build",
    "Bundle pages with esbuild and generate the Go package. Compile or run your Go app separately after generation. orbit build --package_name=orbitgen go build -o server . Flag Default Purpose --mode production Use development for readable scripts without a watcher. --audit_path Unset Write page names and bundle keys to a file. --dep_map_out_dir Unset Write page-to-import relationships to a file for the dependency graph. --spa_entry_path Unset Bundle just one entry relative to the app root and skip Go generation. --spa_out_dir ./dist Destination directory for a standalone page and script. The default browser target is ES2018. TypeScript types are stripped during bundling. See deployment for the files to ship."
  ],
  [
    "./api-commands.html#deploy",
    "CLI reference",
    "orbit deploy",
    "Generate HTML locally for React pages without props. Install the SSR dependencies first. The command writes to ./static by default. Use --static_out_dir to change the destination. orbit deploy --static_out_dir=./site Publish the output directory using your hosting provider. See static HTML exports for an example."
  ],
  [
    "./api-commands.html#tools",
    "CLI reference",
    "orbit tool",
    "Dependency graph Generate the dependency map with a build, then pass the resulting file to dependgraph. The tool writes an HTML visualization and attempts to open it in your browser. orbit build --package_name=orbitgen --dep_map_out_dir=deps.audit orbit tool dependgraph deps.audit --graph=avsd Choose avsd (the default) or dracula for --graph. Despite its name, --dep_map_out_dir takes a filename."
  ],
  [
    "./api-commands.html#clean",
    "CLI reference",
    "orbit clean",
    "Remove the working directory’s .orbit/ tree. Stop any running watcher first. The generated Go package, standalone output, and static exports remain on disk. Rebuild before starting the application again."
  ],
  [
    "./api-commands.html#experimental",
    "CLI reference",
    "Other commands",
    "Command Result orbit experimental Lists available experiments. Use --experimental=ssr to enable React server rendering. orbit version Prints the installed CLI version. orbit help build Shows usage and flags for a command. orbit completion --help Lists shell completion options."
  ],
  [
    "./api-commands.html#upgrade",
    "CLI reference",
    "Upgrading from Webpack",
    "Run orbit build with your existing package name to regenerate Go code and assets together. Remove Webpack, Babel, SWC, and their loaders if no other tools use them. The legacy --experimental=swc setting prints a warning. Keep the polyfills your browsers need. Confirm that your React dependency provides the automatic JSX runtime. For server rendering, deploy the generated stylesheets alongside the scripts. CLI flags from v0.21.0 Update older build scripts to use the new flag names. For a single development build, use orbit build --mode=development. Previous flag Replacement --webdir --app_dir --out --out_dir --pacname --package_name --publicdir --public_path --nodemod --node_modules_dir --depout --dep_map_out_dir --auditpage --audit_path --hotreloadport --hot_reload_port --samefiletimeout --same_file_timeout --staticout --static_out_dir --terminateonstartup Removed"
  ],
  [
    "./changes.html",
    "Changelog",
    "",
    "Browse enhancements and bug fixes by Orbit version."
  ],
  [
    "./changes.html#history",
    "Changelog",
    "Release history",
    "See the full changelog for issue links and the complete list of fixes. v0.21.1 December 30, 2026 Bundling with esbuild, Go server restarts, TypeScript support, standalone SPAs, page routes, and CSS fixes. v0.21.0 February 23, 2023 React hydration, page names for anonymous default exports, and browser error reporting. v0.16.0 July 19, 2022 Faster development startup, index file imports, and isolated React mount points. v0.10.0 May 17, 2022 Static HTML export with orbit deploy and improvements to the development cache. v0.7.1 April 9, 2022 Windows compatibility fixes. v0.7.0 April 8, 2022 Experimental React SSR, dependency graphs, and vanilla JavaScript micro-frontends. v0.3.6 March 20, 2022 Route parsing fixes and detection of new pages during development. v0.3.2 March 13, 2022 Fixes for cached URLs and rapid file edits. v0.3.0 March 11, 2022 Browser reloads during development. v0.2.0 March 8, 2022 Initial release."
  ],
  [
    "./deployment.html",
    "Deployment",
    "",
    "Choose a Go server, a static HTML export, or a standalone single-page app. Each produces a different set of files."
  ],
  [
    "./deployment.html#choose",
    "Deployment",
    "Choose an output",
    "Command Use it when orbit build Your Go handlers choose pages or provide request-specific data. orbit deploy You want pre-rendered React pages on a static host. orbit build --spa_entry_path One frontend entry runs in the browser without a generated Go package."
  ],
  [
    "./deployment.html#go",
    "Deployment",
    "Ship a Go application",
    "Build from the module root. Generate the package before compiling the server so that Go sees the latest page constants and asset versions. orbit build --package_name=orbitgen go build -o server . ./server Ship the binary and .orbit/dist/ together. Include public/index.html if you use a custom template. Preserve their paths relative to the process working directory. Production scripts use versioned URLs under /p/ and immutable cache headers. Deploy the generated code and its assets from the same build. For React SSR, follow the additional runtime requirements."
  ],
  [
    "./deployment.html#static",
    "Deployment",
    "Export static HTML",
    "Orbit uses the Node.js renderer during export. Give each static React page a default component with no parameters. Its filename determines the output filename. pages/index.jsx const Home = () => { return <h1>Welcome aboard</h1> } export default Home orbit deploy --static_out_dir=./site Open site/index.html. The output contains the rendered markup and imported CSS. Upload the directory to a static host. This documentation uses the same command. Orbit skips pages that require props and vanilla scripts during export. Static pages have no hydration script. Include any images, fonts, or external stylesheets referenced by the template in the published directory."
  ],
  [
    "./deployment.html#spa",
    "Deployment",
    "Build a standalone SPA",
    "Use the same pages/index.jsx or another entry that manages its own state in the browser. orbit build --spa_entry_path=pages/index.jsx --spa_out_dir=./dist Serve the resulting index.html and JavaScript bundle together. This mode skips Go package generation and loads imported CSS from the script. If you use client-side routing, configure your host to serve index.html for application paths. Try the standalone example for a React page that displays the browser’s local time."
  ],
  [
    "./development.html",
    "Development",
    "",
    "Choose who runs the Go process, see what triggers a rebuild, and tune the file watcher."
  ],
  [
    "./development.html#managed",
    "Development",
    "Let Orbit run Go",
    "Use --app_entry to have Orbit compile the application, start it, and restart it after Go changes. Run one of these commands from the module root. # All files in the current main package orbit dev --package_name=orbitgen --app_entry=. # A separate main package orbit dev --package_name=orbitgen --app_entry=./cmd/server # A single-file app orbit dev --package_name=orbitgen --app_entry=main.go Use a package path if your app spans multiple Go files. The value goes to go build. A file path compiles just that file. Press Ctrl + C to stop Orbit and the server it started."
  ],
  [
    "./development.html#separate",
    "Development",
    "Run Go separately",
    "Omit --app_entry when using a debugger or another process manager. Start the watcher first so your generated Go package exists. Terminal 1 orbit dev --package_name=orbitgen Terminal 2 go run . Open the address set by your Go application. Orbit handles browser refreshes. Restart the Go process yourself when the generated package or your Go source changes. Stopping Orbit leaves your process running."
  ],
  [
    "./development.html#watcher",
    "Development",
    "What triggers a reload?",
    "Change With --app_entry JS, JSX, TS, TSX, CSS Orbit rebuilds affected open pages and refreshes the browser. A page edited while closed rebuilds when you visit it. Page or route Adding or removing pages, renaming exports, or changing route declarations updates the generated package and restarts Go. Go source Orbit compiles a replacement first. If compilation fails, the last working app keeps serving requests. go.mod, go.sum, go.work The watcher rebuilds the Go app. Test files and vendor directories are skipped. After a build error, check the terminal, fix the file, and save again. In development, the browser console helper getManifest() shows the data the page received."
  ],
  [
    "./development.html#ports",
    "Development",
    "Ports and timing",
    "The reload WebSocket listens on localhost port 3005. Your app chooses its own HTTP port. The quickstart uses 3030. When running two projects, give each a separate HTTP port and reload port. orbit dev --package_name=orbitgen --app_entry=. --hot_reload_port=3006 The watcher waits 500 ms for edits to settle and spaces repeated builds for the same file by 500 ms. Adjust the timing flags for your editor."
  ],
  [
    "./experimental.html",
    "Server rendering",
    "",
    "Render React on the server, then let the browser attach event handlers to the initial HTML."
  ],
  [
    "./experimental.html#dependencies",
    "Server rendering",
    "Install the renderer",
    "Start with the React app and install the Node.js packages that the renderer uses to communicate with Go. npm install @grpc/grpc-js@1 @grpc/proto-loader@0.7 For an empty project, orbit init --experimental=ssr installs React and these packages together. It writes a new package.json, so use the npm command above for existing projects."
  ],
  [
    "./experimental.html#build",
    "Server rendering",
    "Build and run",
    "Generate the package first. The generated Go code imports gRPC and Protocol Buffers, so run go mod tidy after generation. orbit build --experimental=ssr --package_name=orbitgen go mod tidy go run . When the application calls orbitgen.New(), it starts a Node.js renderer on 127.0.0.1:3024. Leave that port free. Launch the app from the directory containing .orbit/ and the required Node modules. View the response source for the quickstart page and look for the greeting inside the heading. Try the counter to verify the page also responds to clicks after hydration."
  ],
  [
    "./experimental.html#props",
    "Server rendering",
    "Choose when to render",
    "A page with a props argument is rendered per request. The browser hydrates the HTML with the same data. Keep the initial render consistent in both environments. Access browser-only APIs such as window inside event handlers or effects. In a production SSR build, a React page with no parameters is eligible for pre-rendering when the app starts. Orbit serves that saved HTML without a client script. Use a props argument for an interactive page, even when its initial data is empty. pages/about.jsx // orbit:route /about const About = () => { return <h1>About the mission</h1> } export default About To generate HTML files ahead of time for a static host, use orbit deploy."
  ],
  [
    "./experimental.html#development",
    "Server rendering",
    "Develop with SSR",
    "orbit dev --experimental=ssr --package_name=orbitgen --app_entry=. Development keeps the browser scripts active for live reload. If a change to server-side component code doesn’t appear in the initial HTML, restart the app to reload the Node renderer. Keep the full .orbit/ folder with your app for deployment. It contains the renderer, protocol definition, scripts, and per-page CSS."
  ],
  [
    "./go-api.html",
    "Go API",
    "",
    "Use the local Go package generated by Orbit to register handlers, render pages, and serve browser assets."
  ],
  [
    "./go-api.html#new",
    "Go API",
    "New",
    "func New() (*Serve, error) Build with --package_name=orbitgen and import your module’s orbitgen directory. New initializes the HTTP mux, reads the public template, and runs startup tasks such as the optional React renderer. app, err := orbitgen.New() if err != nil { log.Fatal(err) }"
  ],
  [
    "./go-api.html#pages",
    "Go API",
    "PageRender",
    "Orbit generates a typed string constant for each page. The value identifies the bundle. Refer to the constant so your Go code stays independent of the generated filename. Default export Go constant Hello orbitgen.HelloPage DashboardPage orbitgen.DashboardPage status orbitgen.StatusPage Use distinct named exports across your entries. Check orb_env.go for the exact constants or generate an audit file."
  ],
  [
    "./go-api.html#handlers",
    "Go API",
    "HandleFunc and HandlePage",
    "func (*Serve) HandleFunc(path string, handler func(*Request)) func (*Serve) HandlePage(path string, page DefaultPage) Use HandleFunc for an inline handler. A DefaultPage is a type with a Handle(*Request) method. Use it to group handler logic with its dependencies. type Greeting struct { Name string } func (g Greeting) Handle(c *orbitgen.Request) { c.RenderPage(orbitgen.HelloPage, map[string]string{\"name\": g.Name}) } Register it inside main before starting the server. app.HandlePage(\"/welcome\", Greeting{Name: \"Ada\"})"
  ],
  [
    "./go-api.html#request",
    "Go API",
    "Request",
    "Field Use Request The original *http.Request, including the method, path, and query. Response The http.ResponseWriter. Set headers or return an HTTP error here. Slugs A map of named path segments to their string values. RenderPage Render one page and write the HTTP response. RenderPages Render multiple pages with a shared JSON payload. See routing and data for an example that reads c.Slugs."
  ],
  [
    "./go-api.html#render",
    "Go API",
    "RenderPage and RenderPages",
    "For a single page, pass the page first. c.RenderPage(orbitgen.HelloPage, map[string]string{\"name\": \"Ada\"}) For multiple pages, pass the shared data first, followed by the page constants. props := map[string]string{\"name\": \"Ada\", \"role\": \"pilot\"} c.RenderPages(props, orbitgen.HelloPage, orbitgen.StatusPage) Both functions write to the response directly. Use one call per request. If JSON encoding fails, Orbit returns HTTP 500."
  ],
  [
    "./go-api.html#props",
    "Go API",
    "SetPageProps",
    "func (*Serve) SetPageProps( page PageRender, handler func() map[string]interface{}, ) error Supply a callback for a page with an orbit:route declaration. Passing a page without that comment returns ErrPageNotInRouteTable. The callback receives no request argument."
  ],
  [
    "./go-api.html#serve",
    "Go API",
    "Serve",
    "mux := app.Serve() log.Fatal(http.ListenAndServe(\":3030\", mux)) Call Serve() once after registering handlers. It registers the declared page routes and returns a MuxHandler with Handle, HandleFunc, and ServeHTTP. You can pass it through standard Go middleware. Reserve /p/ for generated assets."
  ],
  [
    "./index.html",
    "Orbit Docs",
    "",
    "Build web apps with Go, React, and vanilla JavaScript. Learn how to serve pages, pass data from Go, and deploy with Orbit."
  ],
  [
    "./index.html#installation",
    "Orbit Docs",
    "Installation",
    "Install the Orbit CLI with Go 1.18 or later. go install github.com/GuyARoss/orbit@latest Run orbit version to verify the installation. If the command is missing, check your PATH."
  ],
  [
    "./index.html#guides",
    "Orbit Docs",
    "Explore the guides",
    "React Pass data from a Go handler to a React component. Vanilla JavaScript Build an interactive page with the browser’s own APIs. Micro-frontends Combine independent components on a single route."
  ],
  [
    "./index.html#how-it-works",
    "Orbit Docs",
    "How Orbit works",
    "Orbit turns each default export in pages/ into a browser script and a Go constant. Your HTTP handler chooses which page to render and what data to send. main.go app.HandleFunc(\"/\", func(c *orbitgen.Request) { c.RenderPage(orbitgen.HelloPage, map[string]string{\"name\": \"Ada\"}) }) Orbit serializes the data as JSON. A React component receives it as props, and a vanilla JavaScript function receives it as its first argument. Follow the quickstart to run this handler."
  ],
  [
    "./index.html#reference",
    "Orbit Docs",
    "Reference",
    "CLI reference Look up commands, flags, and default paths. Go API Explore the generated package and request methods. Troubleshooting Diagnose build, reload, and rendering issues."
  ],
  [
    "./javascript.html",
    "Vanilla JavaScript",
    "",
    "Use a plain JavaScript function as a page. You can ship this example with Go and the Orbit CLI alone."
  ],
  [
    "./javascript.html#setup",
    "Vanilla JavaScript",
    "Start a Go module",
    "In an empty directory, run the following commands. If you’re using the quickstart project, keep its Go module and add the files below. go mod init example.com/hello mkdir pages public A page that imports only local JavaScript needs no npm packages. Skip orbit init for this setup."
  ],
  [
    "./javascript.html#template",
    "Vanilla JavaScript",
    "Add a target element",
    "Orbit runs your default function after the window loads. Give it a target in the shared HTML template. public/index.html <!doctype html> <html> <head><title>Mission status</title></head> <body> <button id=\"status\" type=\"button\"></button> </body> </html>"
  ],
  [
    "./javascript.html#function",
    "Vanilla JavaScript",
    "Export a function",
    "The function receives the JSON data supplied by Go. Use textContent to show text, then attach any event listeners you need. A .ts file uses the same calling convention. pages/status.js const Status = ({ name }) => { const button = document.getElementById(\"status\") button.textContent = \"Check in as \" + name button.onclick = () => { button.textContent = name + \" is online\" } } export default Status"
  ],
  [
    "./javascript.html#serve",
    "Vanilla JavaScript",
    "Run the page",
    "main.go package main import ( \"log\" \"net/http\" \"example.com/hello/orbitgen\" ) func main() { app, err := orbitgen.New() if err != nil { log.Fatal(err) } app.HandleFunc(\"/\", func(c *orbitgen.Request) { c.RenderPage(orbitgen.StatusPage, map[string]string{\"name\": \"Ada\"}) }) log.Fatal(http.ListenAndServe(\":3030\", app.Serve())) } orbit dev --package_name=orbitgen --app_entry=. Open localhost:3030 and click Check in as Ada. The text should change to Ada is online. To include a React greeting on this page, see micro-frontends."
  ],
  [
    "./micro-frontend-guide.html",
    "Micro-frontends",
    "",
    "Serve a React greeting and a vanilla JavaScript control together. Both receive the same data from a single Go handler."
  ],
  [
    "./micro-frontend-guide.html#pages",
    "Micro-frontends",
    "Create two entry points",
    "Start with the quickstart. Keep the React page and add a vanilla function. Each default export gets a separate browser bundle and a Go constant. pages/hello.jsx const Hello = ({ name }) => { return <h1>Welcome aboard, {name}!</h1> } export default Hello pages/status.js const Status = ({ name, role }) => { const button = document.getElementById(\"status\") button.textContent = \"Show role\" button.onclick = () => { button.textContent = name + \" is the \" + role } } export default Status"
  ],
  [
    "./micro-frontend-guide.html#template",
    "Micro-frontends",
    "Give each page its own DOM",
    "Orbit creates a separate mount point for each React page. Supply the button that the vanilla script expects. Create the public/ directory if it doesn’t exist. public/index.html <!doctype html> <html> <head><title>Crew</title></head> <body> <button id=\"status\" type=\"button\"></button> </body> </html> The vanilla function runs on window load. Keep its DOM changes outside React’s mount point so a React update won’t replace them."
  ],
  [
    "./micro-frontend-guide.html#render",
    "Micro-frontends",
    "Render both pages",
    "Replace the root handler in main.go with this one. RenderPages takes the shared data first, followed by one or more page constants. app.HandleFunc(\"/\", func(c *orbitgen.Request) { props := map[string]string{\"name\": \"Ada\", \"role\": \"pilot\"} c.RenderPages(props, orbitgen.HelloPage, orbitgen.StatusPage) }) orbit dev --package_name=orbitgen --app_entry=. Open localhost:3030. The heading greets Ada. Click Show role to see Ada is the pilot. Each page can read all the shared props. To give two components different versions of a value, use distinct keys or nested objects."
  ],
  [
    "./micro-frontend-guide.html#styles",
    "Micro-frontends",
    "Keep styles independent",
    "Use CSS modules for component-specific styles. If both controls use a class called title, import it from separate files to keep their rules independent. The micro-frontend example takes this pattern further with four page entries and one handler."
  ],
  [
    "./project-structure.html",
    "Project structure",
    "",
    "Learn which files you write, which files Orbit generates, and how to keep a separate frontend directory."
  ],
  [
    "./project-structure.html#source",
    "Project structure",
    "Source files",
    "Run Orbit from the project root. In the quickstart, the Go module and frontend live side by side. hello-orbit/ ├── go.mod ├── main.go ├── package.json ├── pages/ │ └── hello.jsx ├── components/ │ └── greeting.jsx └── public/ └── index.html Only pages/ is required for page discovery. Orbit reads files there and one directory below it. Keep reusable components outside that tree so Orbit won’t treat each one as a page. File How Orbit uses it .jsx, .tsx A React component with a default export. Use an uppercase component name. .js, .ts A default function that runs on the browser load event. Declaration files ending in .d.ts are skipped. .css An imported stylesheet with locally scoped classes. .html Imported as text. The public HTML template is read separately."
  ],
  [
    "./project-structure.html#template",
    "Project structure",
    "Customize the HTML",
    "Use public/index.html to share head and body content across pages. Use plain opening and closing tags for head and body so the template reader can find them. public/index.html <!doctype html> <html> <head> <title>Hello Orbit</title> <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"> </head> <body> <header>Mission control</header> </body> </html> Orbit creates a mount point for each React page. Add your own target element for vanilla JavaScript. Serve any other files referenced by the template yourself."
  ],
  [
    "./project-structure.html#output",
    "Project structure",
    "Generated files",
    "orbit build --package_name=orbitgen Path Contents orbitgen/orb_env.go Page constants, route metadata, renderer code, and cache versions. orbitgen/orb_http.go HTTP handlers and the asset server mounted at /p/. orbitgen/orb_test.go Tests for the generated HTTP package. .orbit/dist/ Page scripts and, for server rendering, stylesheets and pre-rendered pages. .orbit/base/ Build files including the optional Node.js renderer. .orbit/assets/ The protocol definition used by the renderer. Make your changes in source files. Orbit rewrites generated code on subsequent builds. The default package name is orbit. The guides use orbitgen consistently so it’s clear which package to import."
  ],
  [
    "./project-structure.html#separate",
    "Project structure",
    "Use a frontend directory",
    "For a project with ui/pages/, ui/node_modules/ and ui/public/, set each path relative to the working directory. The Go package still goes in ./orbitgen. orbit dev --package_name=orbitgen --app_entry=. \\ --app_dir=./ui --node_modules_dir=./ui/node_modules \\ --public_path=./ui/public/index.html Use the same path flags for your production build. See the CLI reference for defaults."
  ],
  [
    "./quickstart.html",
    "Quickstart",
    "",
    "Create a React page, pass it a name from Go, and see changes in your browser."
  ],
  [
    "./quickstart.html#prerequisites",
    "Quickstart",
    "Prerequisites",
    "Install Go 1.18 or later to build Orbit and run the HTTP server. This React example also uses Node.js and npm to install frontend packages. go version node --version npm --version"
  ],
  [
    "./quickstart.html#installation",
    "Quickstart",
    "Install Orbit",
    "Install the latest release of the Orbit CLI from any directory. go install github.com/GuyARoss/orbit@latest Run orbit version to verify the installation. If your shell can’t find Orbit, check your PATH."
  ],
  [
    "./quickstart.html#create",
    "Quickstart",
    "Create a project",
    "Create a project directory, initialize a Go module, and install React. mkdir hello-orbit cd hello-orbit go mod init example.com/hello mkdir pages npm install react@16.14.0 react-dom@16.14.0 These versions match the examples in this repository. Orbit includes esbuild and uses the automatic JSX runtime, so there’s no separate bundler to install."
  ],
  [
    "./quickstart.html#page",
    "Quickstart",
    "Write a React page",
    "Save the following file. The named component Hello gives Orbit the name for the Go constant HelloPage. pages/hello.jsx const Hello = ({ name }) => { return <h1>Hello, {name}!</h1> } export default Hello"
  ],
  [
    "./quickstart.html#handler",
    "Quickstart",
    "Serve the page from Go",
    "The handler below passes a map with one key, name. The development command in the next step creates the local orbitgen package before it compiles your app. main.go package main import ( \"log\" \"net/http\" \"example.com/hello/orbitgen\" ) func main() { app, err := orbitgen.New() if err != nil { log.Fatal(err) } app.HandleFunc(\"/\", func(c *orbitgen.Request) { c.RenderPage(orbitgen.HelloPage, map[string]string{\"name\": \"Ada\"}) }) log.Fatal(http.ListenAndServe(\":3030\", app.Serve())) } If you chose a different module name, replace example.com/hello in the import with the module path in your go.mod."
  ],
  [
    "./quickstart.html#run",
    "Quickstart",
    "Run the app",
    "orbit dev --package_name=orbitgen --app_entry=. Open localhost:3030. You should see Hello, Ada! Change the greeting in the JSX file and save. Orbit refreshes your browser. Change the name in Go and Orbit also rebuilds and restarts your app. Press Ctrl + C to stop both processes. To run Go under a debugger, follow the separate server setup."
  ],
  [
    "./quickstart.html#build",
    "Quickstart",
    "Try a production build",
    "Stop development first. Build the browser assets and Go package, then start the app without the watcher. orbit build --package_name=orbitgen go run . Reload the same URL. The greeting should still work. Next, read a name from the URL or style the greeting."
  ],
  [
    "./react-guide.html",
    "React",
    "",
    "Render a component with Go data and add an interactive counter that runs entirely in the browser."
  ],
  [
    "./react-guide.html#setup",
    "React",
    "Set up React",
    "Start with the quickstart or adapt the basic React example. This guide assumes a Go module with a pages/ directory and the generated package name orbitgen. For an existing frontend, install the versions the generated renderer uses. The client entry calls ReactDOM.render and imports the automatic JSX runtime. npm install react@16.14.0 react-dom@16.14.0"
  ],
  [
    "./react-guide.html#component",
    "React",
    "Create a component",
    "Replace the greeting from the quickstart. Keep the export name so the Go constant stays the same. The counter starts at zero each time the page loads. pages/hello.jsx import { useState } from \"react\" const Hello = ({ name }) => { const [count, setCount] = useState(0) return ( <main> <h1>Hello, {name}!</h1> <button onClick={() => setCount(count + 1)}> Clicks: {count} </button> </main> ) } export default Hello Orbit creates the React mount point. You can import components from outside pages/ without creating additional Go page constants."
  ],
  [
    "./react-guide.html#props",
    "React",
    "Pass props from Go",
    "Replace the app.HandleFunc call in main.go. The handler takes the name from the query string and supplies a fallback. app.HandleFunc(\"/\", func(c *orbitgen.Request) { name := c.Request.URL.Query().Get(\"name\") if name == \"\" { name = \"Ada\" } c.RenderPage(orbitgen.HelloPage, map[string]string{\"name\": name}) }) orbit dev --package_name=orbitgen --app_entry=. Visit localhost:3030/?name=Sam. Click the button a few times. The name comes from the HTTP request, while React keeps the count until the next reload. Orbit writes props to the page’s JSON manifest. Only pass fields you want the visitor to see."
  ],
  [
    "./react-guide.html#typescript",
    "React",
    "Use TypeScript",
    "Rename hello.jsx to hello.tsx and type the props. Keep one copy of the page so the export name stays unique. pages/hello.tsx type Greeting = { name: string } const Hello = ({ name }: Greeting) => { return <h1>Hello, {name}!</h1> } export default Hello Orbit uses esbuild to strip types and compile JSX. Run your project’s type checker separately. For a server-rendered first response, see server rendering."
  ],
  [
    "./routing.html",
    "Routing and data",
    "",
    "Read a value from the URL, send typed data to the browser, or give a page its own route."
  ],
  [
    "./routing.html#slugs",
    "Routing and data",
    "Capture a path segment",
    "In the quickstart handler, add a route before calling app.Serve(). Braces identify the part of the path that Orbit should put in c.Slugs. app.HandleFunc(\"/hello/{name}\", func(c *orbitgen.Request) { props := map[string]string{\"name\": c.Slugs[\"name\"]} c.RenderPage(orbitgen.HelloPage, props) }) Visit /hello/Maya to see Hello, Maya! Orbit registers the prefix before the first placeholder and reads segments by position. Validate any additional segments you depend on in the handler."
  ],
  [
    "./routing.html#data",
    "Routing and data",
    "Shape the response",
    "Pass a map or a struct with exported fields. Use JSON tags to match the property names your component expects. type Greeting struct { Name string `json:\"name\"` } app.HandleFunc(\"/welcome\", func(c *orbitgen.Request) { c.Response.Header().Set(\"Cache-Control\", \"private\") c.RenderPage(orbitgen.HelloPage, Greeting{Name: \"Ada\"}) }) Use c.Request to read headers, cookies, and query parameters. Set any response headers before rendering. Rendering writes the response, so return immediately after handling an error."
  ],
  [
    "./routing.html#declaration",
    "Routing and data",
    "Declare a route in the page",
    "For a fixed path, put a route comment on its own line in the source file. Orbit registers the route when you call app.Serve(). pages/crew.jsx // orbit:route /crew const Crew = ({ name }) => { return <p>Crew member: {name}</p> } export default Crew Provide the data with SetPageProps before starting the HTTP server. Orbit calls the function for each request. With no callback, the page receives an empty object. err = app.SetPageProps(orbitgen.CrewPage, func() map[string]interface{} { return map[string]interface{}{\"name\": \"Ada\"} }) if err != nil { log.Fatal(err) } Register each path once. If a page declares /crew, an additional Go handler for that path conflicts with it. Choose HandleFunc when you need to inspect the request."
  ],
  [
    "./routing.html#assets",
    "Routing and data",
    "Serve additional files",
    "Orbit uses /p/ for its bundles. Mount your images or downloads under a separate prefix on the returned mux. mux := app.Serve() images := http.FileServer(http.Dir(\"./images\")) mux.Handle(\"/images/\", http.StripPrefix(\"/images/\", images)) log.Fatal(http.ListenAndServe(\":3030\", mux))"
  ],
  [
    "./styling.html",
    "CSS modules",
    "",
    "Import a stylesheet from a page and keep class names local, even when several components share a document."
  ],
  [
    "./styling.html#module",
    "CSS modules",
    "Create a CSS module",
    "Add a file beside the greeting component. Orbit treats imported .css files as CSS modules, so a special filename suffix is optional. pages/hello.css .title { color: #6041c9; font-size: 2.5rem; letter-spacing: -0.04em; } Import the class map and read the property that matches the selector. pages/hello.jsx import styles from \"./hello.css\" const Hello = ({ name }) => { return <h1 className={styles.title}>Hello, {name}!</h1> } export default Hello For a vanilla page, assign styles.title to the element’s className property. In development, change the color and save to refresh the page."
  ],
  [
    "./styling.html#scope",
    "CSS modules",
    "Share or isolate styles",
    "Orbit scopes local names by the stylesheet’s project-relative path. Two files named styles.css in different folders can both declare .title. Import the same file from both components when you want them to share the class. Type selectors like body apply to the whole document. Use :global() to target a class you set directly in the shared template. :global(.site-header) { padding: 1rem; }"
  ],
  [
    "./styling.html#output",
    "CSS modules",
    "Where the CSS goes",
    "Build How the browser receives styles Client or SPA The page script appends a style element before rendering the page. React SSR Orbit reads the matching .css file from .orbit/dist and inlines it in the HTML head before hydration. Ship the folder with your app. orbit deploy Each exported HTML file includes its own styles and works with JavaScript disabled. Stylesheets referenced by a link in public/index.html remain external. Serve them explicitly or copy them to your static host."
  ],
  [
    "./troubleshooting.html",
    "Troubleshooting",
    "",
    "Start with the symptom you see in the terminal or browser. These checks cover the most common setup and rendering problems."
  ],
  [
    "./troubleshooting.html#version",
    "Troubleshooting",
    "Unknown flag or missing CLI",
    "If your shell can’t find Orbit, check go env GOBIN. When it’s empty, look in the bin directory under go env GOPATH. Add that directory to your shell’s search path. For an unknown flag, run orbit dev --help or orbit build --help to check the spelling. Look for a second executable earlier on your path with command -v orbit or Get-Command orbit in PowerShell. The Quickstart installs the latest release. For features merged into master since that release, install the development build from any directory. go install github.com/GuyARoss/orbit@master orbit version"
  ],
  [
    "./troubleshooting.html#pages",
    "Troubleshooting",
    "Missing page or Go package",
    "Run from the directory containing pages/ or set --app_dir. Orbit discovers files in that directory and its immediate subdirectories. Use a named default export, and capitalize the component name for JSX. orbit build --package_name=orbitgen --audit_path=pages.audit Check the audit file for the page. Confirm that your Go import starts with the module path from go.mod and ends with the generated directory. Keep the same package name in development and production."
  ],
  [
    "./troubleshooting.html#imports",
    "Troubleshooting",
    "Cannot resolve a module",
    "Install frontend dependencies where the page can import them. For a missing react/jsx-runtime, check your installed React version. The React example uses React and React DOM 16.14. When the frontend lives in a subdirectory, set the package and template paths. A relative import resolves from the file that imports it."
  ],
  [
    "./troubleshooting.html#reload",
    "Troubleshooting",
    "Server or browser won’t reload",
    "orbit dev alone watches frontend files. Start Go separately or pass --app_entry=. to let Orbit run it. If your package spans multiple files, use its directory instead of one main.go file. Open the app’s own HTTP port and check the browser console for a failed WebSocket. If port 3005 is busy, try --hot_reload_port=3006. A Go compilation error leaves the previous process running. Fix the terminal error and save again."
  ],
  [
    "./troubleshooting.html#assets",
    "Troubleshooting",
    "Blank page or missing styles",
    "Inspect requests under /p/ in the browser’s Network panel. A 404 can mean that your app is running outside its working directory or that assets and generated Go files came from different builds. Stop the app, then rebuild the generated assets. orbit clean removes the entire .orbit/ directory. orbit clean orbit build --package_name=orbitgen go run . For local styles, use the imported class map instead of a literal class name. For SSR, keep each generated CSS file alongside its script."
  ],
  [
    "./troubleshooting.html#ssr",
    "Troubleshooting",
    "Renderer errors or empty exports",
    "Check that Node.js is on your path, the gRPC packages are installed, and port 3024 is available. Stop other SSR instances before running a static export. If a page is missing from the output, check its function signature. Only React pages with no parameters qualify for static generation. For browser-dependent code, move DOM access into an effect or a click handler."
  ]
]
