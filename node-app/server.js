const http = require("http");

const server = http.createServer((req, res) => {
    res.writeHead(200, { "Content-Type": "text/plain" });
    res.end("Hello! Node.js Application V2 - Successfully built using GitHub Actions CI Pipeline.\n");
});

server.listen(3000, () => {
    console.log("Node.js server running on port 3000");
});
