// encounter.js: the shared output helper for operator Node scripts.
// See references/encounter_format.md (bundled with the encounter skill) for the rules.
// It prints byte-identical output to encounter.sh and go/encounter.go.
//
// Narration is printed when stdout is a TTY. Plain one-line-per-step output
// is printed when stdout is piped, when PLAIN=1, when ENCOUNTER=0, or when
// the script was passed --plain. ENCOUNTER=1 forces narration even when
// piped. Never print narration by hand; every line comes from this module.
import fs from 'node:fs'

const st = {
  script: '',
  open: '',
  target: '',
  reason: '',
  start: 0,
  cast: 0,
  hit: 0,
  miss: 0,
  narrate: detect(process.argv.slice(2))
}

function detect (args) {
  if (process.env.ENCOUNTER === '1') return true
  if (process.env.ENCOUNTER === '0' || process.env.PLAIN === '1') return false
  if (args.includes('--plain')) return false
  return Boolean(process.stdout.isTTY)
}

// Writes are synchronous so nothing is lost when a crit or end exits.
const write = (s) => fs.writeSync(1, s)

let exit = (code) => process.exit(code)

// setNarrate and setExit override TTY detection and process.exit for tests.
export function setNarrate (b) { st.narrate = b }
export function setExit (fn) { exit = fn }

function fail (msg) {
  fs.writeSync(2, `encounter: ${msg}\n`)
  exit(70)
}

function dur () {
  const secs = Math.floor((Date.now() - st.start) / 1000)
  if (secs < 60) return `${secs}s`
  return `${Math.floor(secs / 60)}m${secs % 60}s`
}

const line = (label, text) => write(`${label.padEnd(8)}${text}\n`)
const firstLine = (s) => s.split('\n')[0]

function printDetail (detail, failing) {
  if (!detail) return
  if (failing && detail === firstLine(detail)) return
  const indent = st.narrate ? '        ' : '  '
  for (const l of detail.replace(/\n$/, '').split('\n')) write(`${indent}${l}\n`)
}

function open (step, target, reason) {
  if (st.open) fail(`cast ${st.open} was never closed before ${step}`)
  st.open = step
  st.target = target
  st.reason = reason
  st.start = Date.now()
  st.cast++
}

function meta (head, detail, failing) {
  let m = `${head}, ${dur()}`
  if (failing && detail) m += `, ${firstLine(detail)}`
  return m
}

function closeCast (roll, plain, dm, meta, detail, failing) {
  if (!st.open) fail(`${roll} called with no open cast`)
  if (st.narrate) {
    line('DM', dm)
    printDetail(detail, failing)
    line('ROLL', `${roll} (${meta})`)
  } else {
    let step = st.open
    if (st.target) step += ` on ${st.target}`
    if (st.reason) step += ` (because: ${st.reason})`
    write(`[${st.script}] ${step} ... ${plain} (${meta})\n`)
    printDetail(detail, failing)
  }
  st.open = ''
  st.target = ''
  st.reason = ''
}

// begin opens the encounter and prints the header.
export function begin (script) {
  st.script = script
  st.open = ''
  st.cast = 0
  st.hit = 0
  st.miss = 0
  if (st.narrate) write(`=== ENCOUNTER: ${script} ===\n`)
}

// cast declares a step. step is the real function or command name. target
// names the host, service, database or table it acts on.
export function cast (step, target = '') {
  open(step, target, '')
  if (st.narrate) line('PLAYER', target ? `I cast ${step} on ${target}.` : `I cast ${step}.`)
}

// respond declares a retry, fallback or rollback step taken because of a
// previous miss or failed saving throw.
export function respond (step, reason) {
  open(step, '', reason)
  if (st.narrate) line('PLAYER', `In response, I cast ${step}, because ${reason}.`)
}

// hit closes the open cast as a success.
export function hit (dm, code = 0, detail = '') {
  st.hit++
  closeCast('hit', 'ok', dm, meta(`exit ${code}`, detail, false), detail, false)
}

// miss closes the open cast as a failure the script survives.
export function miss (dm, code = 1, detail = '') {
  st.miss++
  closeCast('miss', 'miss', dm, meta(`exit ${code}`, detail, true), detail, true)
}

// crit closes the open cast as a fatal failure, ends the encounter and exits.
export function crit (dm, code = 1, detail = '') {
  st.miss++
  closeCast('critical miss', 'FAIL', dm, meta(`exit ${code}`, detail, true), detail, true)
  end(code)
}

// save closes the open cast as a check or wait that passed or failed.
export function save (result, check, dm, detail = '') {
  if (result === 'pass') {
    st.hit++
    closeCast('saving throw passed', 'check passed', dm, meta(check, detail, false), detail, false)
  } else if (result === 'fail') {
    st.miss++
    closeCast('saving throw failed', 'check failed', dm, meta(check, detail, true), detail, true)
  } else {
    fail(`save expects pass or fail, got '${result}'`)
  }
}

// rest sleeps for seconds and says why. It may not be called inside a cast.
export async function rest (seconds, reason) {
  if (st.open) fail(`rest called while cast ${st.open} is open`)
  if (st.narrate) line('PLAYER', `I rest for ${seconds}s, because ${reason}.`)
  else write(`[${st.script}] rest ${seconds}s: ${reason}\n`)
  await new Promise((resolve) => setTimeout(resolve, seconds * 1000))
}

// end prints the tally and exits with code. 0 is a victory.
export function end (code = 0) {
  if (st.open) fail(`end called while cast ${st.open} is open`)
  const verdict = code === 0 ? 'the party is victorious' : 'the party retreats'
  if (st.narrate) {
    write(`=== ENCOUNTER ENDS: ${verdict}. ${st.cast} cast, ${st.hit} hit, ${st.miss} miss. exit ${code} ===\n`)
  } else {
    write(`[${st.script}] done. ${st.cast} cast, ${st.hit} hit, ${st.miss} miss. exit ${code}\n`)
  }
  exit(code)
}
