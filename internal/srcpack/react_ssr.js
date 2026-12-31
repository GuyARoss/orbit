import * as grpc from "@grpc/grpc-js"
import { loadSync } from "@grpc/proto-loader"
import React from "react"
import { renderToString } from "react-dom/server"

const definition = loadSync("./.orbit/assets/com.proto", { keepCase: true, defaults: true })
const proto = grpc.loadPackageDefinition(definition)
const server = new grpc.Server()
server.addService(proto.main.ReactRenderer.service, {
    Render({ request }, callback) {
        try {
            const page = pages.get(request.BundleID)
            const element = React.createElement(page, JSON.parse(request.JSONData))
            callback(null, { StaticContent: renderToString(element) })
        } catch (error) {
            callback(error)
        }
    },
})
server.bindAsync("127.0.0.1:3024", grpc.ServerCredentials.createInsecure(), error => {
    if (error) throw error
    server.start()
    console.log("boot success")
})
