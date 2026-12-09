# Third-party notices

GramRift is an independent implementation. The initial experimental web GraphQL and DGW protocol profile and framing behavior were informed by Aerogram v0.2.1 (commit 2c2a589b2dbe8717d964c86262de2bbf0dafa5a4, MIT). The following notice is retained for the adapted protocol logic.

MIT License

Copyright (c) 2026 Aerogram contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

Other protocol-maintenance design references: mautrix/meta (AGPL, behavior and public changelogs consulted; no source code incorporated), and GOWA (gateway design reference).

Additional observed GraphQL operation identifiers and request field names were consulted from [ashsawtech/igrapiweb](https://github.com/ashsawtech/igrapiweb). GramRift uses its own Go implementation; no Python runtime dependency or source code from that repository is incorporated.

Pending inbox endpoint names were consulted from [subzeroid/instagrapi](https://github.com/subzeroid/instagrapi). No source or mobile authentication implementation is incorporated.

Swagger UI v5.17.14 (Apache-2.0), https://github.com/swagger-api/swagger-ui, official distribution files are vendored under cmd/gramrift/swagger/ with the upstream LICENSE.

The Instagram raw-byte web attachment endpoint and protocol field names were consulted from the public mautrix/meta implementation (`pkg/messagix/httpclient/rupload.go` and endpoint definitions, AGPL). GramRift uses its independent implementation and existing session handling; no upstream source file or dependency is incorporated.

Instagram Notes, selected conversation presence, and Reel composer protocol field names and observed operation IDs were consulted from [kota-zo/Mosaik](https://github.com/kota-zo/Mosaik) and [proyecto26/instagram-ai-plugin](https://github.com/proyecto26/instagram-ai-plugin). The Go implementations are independent; no source files or runtime dependencies from these projects are bundled.
