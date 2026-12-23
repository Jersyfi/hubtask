// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A stand-in for a live document's server that speaks over real sockets: it hands out an empty
// document and relays awareness, as presentation/realtime does. For a walk that asks what a closed
// connection leaves behind: Playwright's own `routeWebSocket` keeps every socket it replaced in a
// map of the page, and through its handlers the editor and the document.

import { createHash } from 'node:crypto';
import { createServer } from 'node:http';

const BINARY = 2;
const CLOSE = 8;
/** An empty state, the end of the hand-out, and the question for the client's state. */
const HAND_OUT = [[0, 1, 2, 0, 0], [102, 0], [0, 0, 1, 0]];
const AWARENESS = 1;

/** One unmasked frame, as a server sends it. */
function frame(kind, payload) {
  const length = payload.length < 126 ? [payload.length] : [126, payload.length >> 8, payload.length & 0xff];
  return Buffer.concat([Buffer.from([0x80 | kind, ...length]), Buffer.from(payload)]);
}

/** Calls `take` with each whole frame a client sends; the walks send none past 64 KiB. */
function frames(socket, take) {
  let waiting = Buffer.alloc(0);
  socket.on('data', (data) => {
    waiting = Buffer.concat([waiting, data]);
    while (waiting.length >= 2) {
      const short = waiting[1] & 0x7f;
      if (short === 127) return socket.destroy();
      const start = short === 126 ? 4 : 2;
      if (waiting.length < start) return;
      const length = short === 126 ? waiting.readUInt16BE(2) : short;
      if (waiting.length < start + 4 + length) return;
      const mask = waiting.subarray(start, start + 4);
      const payload = Buffer.from(waiting.subarray(start + 4, start + 4 + length)).map((byte, at) => byte ^ mask[at % 4]);
      const kind = waiting[0] & 0x0f;
      waiting = waiting.subarray(start + 4 + length);
      take(kind, payload);
    }
  });
}

/** Listens on a free loopback port; `open` holds the sockets open now, `opened` counts all. */
export async function liveServer() {
  const open = new Set();
  const answer = { open, opened: 0 };
  const server = createServer();
  server.on('upgrade', (request, socket) => {
    const accept = createHash('sha1').update(`${request.headers['sec-websocket-key']}258EAFA5-E914-47DA-95CA-C5AB0DC85B11`).digest('base64');
    const protocol = request.headers['sec-websocket-protocol'] ? 'Sec-WebSocket-Protocol: hubtask.v1\r\n' : '';
    socket.write(`HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: ${accept}\r\n${protocol}\r\n`);
    open.add(socket);
    answer.opened += 1;
    socket.on('close', () => open.delete(socket));
    socket.on('error', () => open.delete(socket));
    frames(socket, (kind, payload) => {
      if (kind === CLOSE) return socket.end(frame(CLOSE, payload));
      if (kind !== BINARY || payload[0] !== AWARENESS) return;
      for (const each of open) if (each !== socket) each.write(frame(BINARY, payload));
    });
    for (const message of HAND_OUT) socket.write(frame(BINARY, message));
  });
  await new Promise((done) => { server.listen(0, '127.0.0.1', done); });
  answer.address = `ws://127.0.0.1:${server.address().port}`;
  answer.close = () => new Promise((done) => {
    for (const socket of open) socket.destroy();
    server.close(done);
  });
  return answer;
}
