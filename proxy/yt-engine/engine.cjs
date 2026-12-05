'use strict';
// Run the complete, pinned Maasea response script through its Surge adapter.
const fs = require('node:fs');
const vm = require('node:vm');
const http = require('node:http');
const crypto = require('node:crypto');
const zlib = require('node:zlib');
const MAX = 8 * 1024 * 1024;
const bundle = fs.readFileSync(process.argv[2]);
const ALLOWED_HASHES = new Set([
  'f98483d5f5017514f82502253c0db5ce2d4ffb7839887aa2cadc22666f5a7f12',
  '35382859621d8224381c4aad2b785161ace1805710f9afc8711f722413eb623f',
]);
if (!ALLOWED_HASHES.has(crypto.createHash('sha256').update(bundle).digest('hex'))) throw Error('Bundle hash mismatch');
const script = new vm.Script('$response.body = new Uint8Array(__input); delete __input;\n' + bundle.toString('utf8'), {filename: 'pinned-maasea.js'});
const sessions = new Map();
const routes = new Set(['browse','next','player','search','reel/reel_watch_sequence','guide','account/get_setting','get_watch']);
function transform(input, path, agent, peer) {
    let entry = sessions.get(peer);
    if (!entry || Date.now() - entry.time > 1800000) entry = {store: new Map(),time: Date.now()};
    sessions.delete(peer); sessions.set(peer,entry); entry.time = Date.now();
    while (sessions.size > 32) sessions.delete(sessions.keys().next().value);
    let called = false, output = null, errors = 0;
    // Transactional store: failures must not alter the next response's state.
    const store = new Map(entry.store);
    const context = vm.createContext({
        TextEncoder, TextDecoder,
        __input: input,
        $request: {url: 'https://youtubei.googleapis.com' + path, headers: {'user-agent': agent}},
        $response: {status: 200, headers: {'content-type': 'application/x-protobuf'}},
        $argument: JSON.stringify({lyricLang:'vi',captionLang:'vi',blockUpload:true,blockImmersive:true,blockShorts:false,debug:false}),
        $persistentStore: {
            read: key => store.get(key) ?? null,
            write: (value,key) => {
                if (!['YouTubeAdvertiseInfo','YouTubeConfig'].includes(key) || typeof value !== 'string' || value.length > MAX / 4) throw Error('Store limit');
                store.set(key,value); return true;
            }
        },
        $notification: {post: () => { errors++; }},
        console: {log: () => {errors++;}},
        $done: result => {
            if (called) throw Error('Multiple completions');
            called = true;
            const candidate = result?.response ?? result;
            const bytes = candidate?.body ?? candidate?.bodyBytes;
            if (bytes !== undefined) {
                output = Buffer.from(bytes);
                if (output.length > MAX) throw Error('Output limit');
            }
        }
    }, {codeGeneration:{strings:false,wasm:false}});
    script.runInContext(context, {timeout:1000});
    if (!called || errors) throw Error('Script declined or failed');
    entry.store = store;
    return output;
}
function reply(res,status,headers={},body) {res.writeHead(status,{'Cache-Control':'no-store',...headers});res.end(body);}
if (require.main === module) {
    const server = http.createServer({requestTimeout:10000,headersTimeout:5000},async(req,res)=>{
        if (req.method === 'GET' && req.url === '/__health') return reply(res,200,{},'YT_FULL_ENGINE_READY');
        const url = new URL(req.url,'http://localhost');
        const endpoint = url.pathname.replace(/^\/youtubei\/v1\//,'');
        if (req.method !== 'POST' || !url.pathname.startsWith('/youtubei/v1/') || !routes.has(endpoint)) {req.resume();return reply(res,404);}
        const encoding = String(req.headers['content-encoding'] ?? 'identity').toLowerCase();
        if (!['identity','br','gzip'].includes(encoding)) {req.resume();return reply(res,204);}
        let size=0;
        try {
            const chunks=[];
            for await (const chunk of req) {size+=chunk.length;if(size>MAX)throw Error('Input limit');chunks.push(chunk);}
            let input=Buffer.concat(chunks);
            if (encoding==='br') input=zlib.brotliDecompressSync(input,{maxOutputLength:MAX});
            if (encoding==='gzip') input=zlib.gunzipSync(input,{maxOutputLength:MAX});
            const peer=String(req.headers['x-yt-peer']??'unknown').slice(0,64);
            if (!/^[a-f0-9]{64}$/.test(peer)) throw Error('Invalid peer');
            const agent=String(req.headers['x-yt-agent']??'YouTube').slice(0,512);
            let output=transform(input,req.url,agent,peer);
            console.log(JSON.stringify({event:'yt_full_script',endpoint,modified:output!==null,synthetic:req.headers['x-yt-test']==='1'}));
            if(output===null)return reply(res,204);
            if(encoding==='br')output=zlib.brotliCompressSync(output,{params:{[zlib.constants.BROTLI_PARAM_QUALITY]:4}});
            if(encoding==='gzip')output=zlib.gzipSync(output,{level:4});
            return reply(res,200,{'Content-Encoding':encoding,'Content-Length':output.length,'Content-Type':'application/x-protobuf'},output);
        } catch {
            console.log(JSON.stringify({event:'yt_full_script_fallback',endpoint}));
            if (!res.headersSent) reply(res,204);
        }
    });
    server.maxConnections=8;
    server.listen(8092,'127.0.0.1');
}
module.exports={transform};
