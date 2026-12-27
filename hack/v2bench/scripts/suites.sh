#!/bin/bash
# suites.sh tags name : the suites with those tags, in parallel parts
S=/private/tmp/claude-501/s/669670563708/scratchpad; T="ci,migrated_belluido,$1"; N=$2
cd /Users/bene/projects/src/github.com/belluikit/bellui/.claude/worktrees/probe-v2; rm -f $S/chk_$N.*
MC=$(go env GOMODCACHE) GC=$(go env GOCACHE); GP=$(go env GOPATH)
( V2CHECK=$S/chk_$N.w go test -p 3 -tags $T -timeout 4m ${SKIP:+-skip $SKIP} ./widget/ > $S/su_$N.w 2>&1 ) &
( V2CHECK=$S/chk_$N.c go test -p 3 -tags $T -timeout 4m ./container/... ./layout/ ./canvas/ ./theme/... ./internal/cache/ ./internal/widget/ ./internal/painter/... ./test/ . > $S/su_$N.c 2>&1 ) &
( V2CHECK=$S/chk_$N.d go test -p 3 -tags $T -timeout 4m ./internal/driver/... > $S/su_$N.d 2>&1 ) &
( V2CHECK=$S/chk_$N.g HOME=$S/fakehome GOPATH=$GP GOMODCACHE=$MC GOCACHE=$GC go test -p 2 -tags $T -timeout 4m ./dialog/ > $S/su_$N.g 2>&1 ) & wait
for f in w c d g; do awk '/^(ok|FAIL\t|panic|fatal)|^ *--- FAIL|build failed|setup failed/' $S/su_$N.$f | cut -c1-140; done
echo "-- tree check"; cat $S/chk_$N.* 2>/dev/null | awk '/^RAN/{n++;next}{k[$0]++} END{print n" markers"; for(x in k)print k[x],x}' | sort -rn | cut -c1-170 | head -40
