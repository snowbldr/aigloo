// Node half of the cross-helper golden test. Mirrors scenario.sh and
// go/encounter_test.go. Run via check.sh. The helper is found next to this
// testdata folder; set ENCOUNTER_HELPER if it lives elsewhere.
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const helper = process.env.ENCOUNTER_HELPER || resolve(here, "../encounter.js")
const { begin, cast, respond, hit, miss, crit, save, rest, end } = await import(helper)

if (process.env.SCENARIO === 'crit') {
  begin('demo.sh')
  cast('open_portal', 'remote-host')
  crit('The portal collapses.', 3, 'ssh: connect to host remote-host port 22: Connection refused')
}

begin('demo.sh')
cast('forge_image')
hit('The forge glows. 14 layers cached, 2 rebuilt.')
cast('push_image', 'remote-host')
hit('The image sails to the registry. 512 MB cross the water.', 0, 'digest sha256:abc123')
cast('wait_for_readiness', 'remote-host')
save('fail', 'readiness', 'The webserver does not answer.', 'connection refused')
respond('rollback_webserver.sh', 'you failed a readiness check')
hit('The previous container rises again. Health returns.')
cast('diff_config')
miss('The config drifts from the plan.', 1, '--- want\n+++ got\n-replicas: 2\n+replicas: 1')
await rest(0, 'letting the dust settle')
end(1)
