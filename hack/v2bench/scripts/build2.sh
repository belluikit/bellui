#!/bin/bash
# build.sh variant tags [pl|gal|both]: like the old build.sh, but a failed build leaves no binary and says so.
S=/private/tmp/claude-501/s/669670563708/scratchpad; v=$1; t=$2; w=${3:-both}; export GOPRIVATE=github.com/belluikit; r=0
cp $S/gal.mod $S/gal.$v.mod; cp $S/gal.sum $S/gal.$v.sum; cp $S/player.mod $S/player.$v.mod; cp $S/player.sum $S/player.$v.sum
if [ $w != pl ]; then rm -f $S/pbin/gal_$v; (cd $S/gallery-wt && go test -p 4 -c -mod=mod -modfile=$S/gal.$v.mod -tags "ci,$t" -o $S/pbin/gal_$v .) 2>&1 | tail -8 & fi
if [ $w != gal ]; then rm -f $S/pbin/pl_$v; (cd $S/player-wt && go build -p 4 -mod=mod -modfile=$S/player.$v.mod -tags "$t" -o $S/pbin/pl_$v .) 2>&1 | tail -8 & fi
wait
[ $w = pl ] || [ -x $S/pbin/gal_$v ] || { echo "FAILED gal_$v"; r=1; }
[ $w = gal ] || [ -x $S/pbin/pl_$v ] || { echo "FAILED pl_$v"; r=1; }
[ $r = 0 ] && echo "built $v [$t]"; exit $r
