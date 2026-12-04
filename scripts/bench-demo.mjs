#!/usr/bin/env node
import http2 from 'node:http2'
import http from 'node:http'
import https from 'node:https'
import { performance } from 'node:perf_hooks'

function parseArgs(argv) {
  const opts = {
    base: (process.env.API_BASE || 'https://api.lwm78.top').replace(/\/+$/, ''),
    concurrency: Number(process.env.CONCURRENCY || 100),
    rounds: Number(process.env.ROUNDS || 10),
    gatewayKey: process.env.GATEWAY_API_KEY || '',
    gatewayModel: process.env.GATEWAY_MODEL || 'mimo-v2.6-flash',
  }
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i]
    if (arg === '--base' && argv[i + 1]) opts.base = argv[++i].replace(/\/+$/, '')
    else if (arg === '--concurrency' && argv[i + 1]) opts.concurrency = Number(argv[++i])
    else if (arg === '--rounds' && argv[i + 1]) opts.rounds = Number(argv[++i])
    else if (arg === '--model' && argv[i + 1]) opts.gatewayModel = argv[++i]
  }
  return opts
}

function parseServerDurationMs(headers) {
  const raw = headers['x-server-duration-ms']
  if (raw !== undefined) {
    const val = Number(Array.isArray(raw) ? raw[0] : raw)
    if (Number.isFinite(val)) return val
  }
  const st = headers['server-timing']
  if (st) {
    const str = Array.isArray(st) ? st.join(',') : String(st)
    const match = str.match(/dur=([0-9.]+)/i)
    if (match) return Number(match[1])
  }
  return null
}

function stats(values) {
  if (!values.length) return { count: 0, min: null, avg: null, p50: null, p95: null, max: null }
  const sorted = [...values].sort((a, b) => a - b)
  const sum = sorted.reduce((acc, v) => acc + v, 0)
  const pct = (p) => sorted[Math.min(sorted.length - 1, Math.max(0, Math.ceil((p / 100) * sorted.length) - 1))]
  return {
    count: sorted.length,
    min: sorted[0],
    avg: sum / sorted.length,
    p50: pct(50),
    p95: pct(95),
    max: sorted[sorted.length - 1],
  }
}

const fmt = (v) => (v === null || v === undefined ? 'N/A' : `${v.toFixed(2)} ms`)

function http1Request(targetUrl, method = 'GET', headers = {}, body = null) {
  return new Promise((resolve, reject) => {
    const u = new URL(targetUrl)
    const mod = u.protocol === 'https:' ? https : http
    const start = performance.now()
    const req = mod.request(
      u,
      { method, headers },
      (res) => {
        let firstByteMs = null
        const chunks = []
        res.on('data', (chunk) => {
          if (firstByteMs === null) firstByteMs = performance.now() - start
          chunks.push(chunk)
        })
        res.on('end', () => {
          const totalMs = performance.now() - start
          resolve({
            status: res.statusCode || 0,
            headers: res.headers,
            serverMs: parseServerDurationMs(res.headers),
            firstByteMs: firstByteMs ?? totalMs,
            e2eMs: totalMs,
            body: Buffer.concat(chunks).toString('utf8'),
          })
        })
      },
    )
    req.on('error', reject)
    req.setTimeout(30000, () => req.destroy(new Error('request timeout')))
    if (body) req.write(body)
    req.end()
  })
}

function h2Request(client, path) {
  return new Promise((resolve, reject) => {
    const start = performance.now()
    const req = client.request({ ':method': 'GET', ':path': path })
    let headers = {}
    let status = 0
    req.on('response', (hdrs) => {
      headers = hdrs
      status = Number(hdrs[':status'] || 0)
    })
    req.on('data', () => {})
    req.on('end', () => {
      resolve({
        status,
        serverMs: parseServerDurationMs(headers),
        e2eMs: performance.now() - start,
      })
    })
    req.on('error', reject)
    req.end()
  })
}

async function runHealthSamples(base) {
  console.log(`\n=== 1. Health Endpoint Breakdown (${base}) ===`)
  for (const path of ['/health/live', '/health/ready']) {
    await http1Request(`${base}${path}`)
    const e2e = []
    const srv = []
    let lastStatus = 0
    for (let i = 0; i < 5; i++) {
      const res = await http1Request(`${base}${path}`)
      lastStatus = res.status
      e2e.push(res.e2eMs)
      if (res.serverMs !== null) srv.push(res.serverMs)
    }
    const sStat = stats(srv)
    const eStat = stats(e2e)
    const verdict = sStat.p95 !== null ? (sStat.p95 <= 1000 ? 'PASS (<=1000ms)' : 'FAIL (>1000ms)') : 'NO_HEADER'
    console.log(
      `${path.padEnd(14)} | HTTP ${lastStatus} | Server p50=${fmt(sStat.p50)} p95=${fmt(sStat.p95)} max=${fmt(sStat.max)} | E2E p50=${fmt(eStat.p50)} p95=${fmt(eStat.p95)} | ${verdict}`,
    )
  }
}

async function runConcurrency(base, concurrency, rounds) {
  const isHttps = base.startsWith('https://')
  console.log(`\n=== 2. Concurrency Benchmark (${isHttps ? 'HTTP/2' : 'HTTP/1.1'} -> /health/live) ===`)
  let h2Client = null
  if (isHttps) {
    h2Client = http2.connect(base)
    h2Client.setMaxListeners(0)
  }
  const doReq = () => (h2Client ? h2Request(h2Client, '/health/live') : http1Request(`${base}/health/live`))

  try {
    // Warmup
    await Promise.all(Array.from({ length: Math.min(20, concurrency) }, () => doReq()))

    const execBatch = async (label, batchRounds) => {
      const okE2E = []
      const okSrv = []
      let ok = 0
      let fail = 0
      const wallStart = performance.now()
      for (let r = 0; r < batchRounds; r++) {
        const results = await Promise.allSettled(Array.from({ length: concurrency }, () => doReq()))
        for (const res of results) {
          if (res.status === 'fulfilled' && res.value.status === 200) {
            ok++
            okE2E.push(res.value.e2eMs)
            if (res.value.serverMs !== null) okSrv.push(res.value.serverMs)
          } else {
            fail++
          }
        }
      }
      const wallMs = performance.now() - wallStart
      const total = ok + fail
      const rps = (total / (wallMs / 1000)).toFixed(2)
      const sStat = stats(okSrv)
      const eStat = stats(okE2E)
      const pass = ok / total >= 0.99 && (sStat.p95 === null || sStat.p95 <= 1000)
      console.log(`${label}: ${ok}/${total} (${((ok / total) * 100).toFixed(1)}%) | wall=${wallMs.toFixed(1)} ms | ${rps} RPS`)
      console.log(`  Server-Side (X-Server-Duration-Ms): min=${fmt(sStat.min)} avg=${fmt(sStat.avg)} p50=${fmt(sStat.p50)} p95=${fmt(sStat.p95)} max=${fmt(sStat.max)}`)
      console.log(`  Public E2E RTT (incl. Tunnel/TLS) : min=${fmt(eStat.min)} avg=${fmt(eStat.avg)} p50=${fmt(eStat.p50)} p95=${fmt(eStat.p95)} max=${fmt(eStat.max)}`)
      console.log(`  Verdict (Server p95 <= 1000ms & >=99% 200): ${pass ? 'PASS' : 'FAIL'}`)
      return pass
    }

    const sustainedPass = await execBatch(`Sustained (${concurrency} x ${rounds} = ${concurrency * rounds} reqs)`, rounds)
    const burstPass = await execBatch(`Warm Burst (${concurrency} simultaneous)`, 1)
    return sustainedPass && burstPass
  } finally {
    if (h2Client) h2Client.close()
  }
}

async function runGatewayCheck(base, apiKey, model) {
  if (!apiKey) {
    console.log('\n=== 3. Gateway Check ===\nSkipped (set GATEWAY_API_KEY env var to benchmark /v1/responses non-stream & stream TTFT).')
    return true
  }
  console.log(`\n=== 3. Gateway /v1/responses Check (model=${model}) ===`)
  const headers = { Authorization: `Bearer ${apiKey}`, 'Content-Type': 'application/json' }
  const nonStream = await http1Request(
    `${base}/v1/responses`,
    'POST',
    headers,
    JSON.stringify({ model, input: 'Reply with OK.', max_output_tokens: 16, stream: false }),
  )
  console.log(`Non-stream: HTTP ${nonStream.status} | Server=${fmt(nonStream.serverMs)} | E2E=${fmt(nonStream.e2eMs)}`)

  const stream = await http1Request(
    `${base}/v1/responses`,
    'POST',
    headers,
    JSON.stringify({ model, input: 'Reply with OK.', max_output_tokens: 16, stream: true }),
  )
  console.log(`Stream SSE: HTTP ${stream.status} | Server(initial)=${fmt(stream.serverMs)} | TTFT=${fmt(stream.firstByteMs)} | Total=${fmt(stream.e2eMs)}`)
  return nonStream.status === 200 && stream.status === 200
}

async function main() {
  const opts = parseArgs(process.argv.slice(2))
  await runHealthSamples(opts.base)
  const concPass = await runConcurrency(opts.base, opts.concurrency, opts.rounds)
  const gwPass = await runGatewayCheck(opts.base, opts.gatewayKey, opts.gatewayModel)
  if (!concPass || !gwPass) process.exit(1)
}

main().catch((err) => {
  console.error('Benchmark failed:', err.message)
  process.exit(1)
})
