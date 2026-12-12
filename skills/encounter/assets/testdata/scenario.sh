#!/usr/bin/env bash
# Shell half of the cross-helper golden test. Mirrors scenario.mjs and
# go/encounter_test.go. Run via check.sh.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/../encounter.sh"

if [ "${SCENARIO:-main}" = "crit" ]; then
  begin demo.sh
  cast open_portal remote-host
  crit "The portal collapses." 3 "ssh: connect to host remote-host port 22: Connection refused"
fi

begin demo.sh
cast forge_image
hit "The forge glows. 14 layers cached, 2 rebuilt."
cast push_image remote-host
hit "The image sails to the registry. 512 MB cross the water." 0 "digest sha256:abc123"
cast wait_for_readiness remote-host
save fail readiness "The webserver does not answer." "connection refused"
respond rollback_webserver.sh "you failed a readiness check"
hit "The previous container rises again. Health returns."
cast diff_config
miss "The config drifts from the plan." 1 $'--- want\n+++ got\n-replicas: 2\n+replicas: 1'
rest 0 "letting the dust settle"
end 1
