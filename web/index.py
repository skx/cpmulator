#!/usr/bin/env python3

from http.server import HTTPServer, SimpleHTTPRequestHandler


class Handler(SimpleHTTPRequestHandler):

    def end_headers(self):
        self.send_header("Cross-Origin-Opener-Policy", "same-origin")
        self.send_header("Cross-Origin-Embedder-Policy", "require-corp")
        super().end_headers()


server = HTTPServer(("localhost", 8000), Handler)

print("Serving cpmulator at http://localhost:8000")
server.serve_forever()
