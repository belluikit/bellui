# rz.py rounds variants...: DaySong's resize, one at a time, alternating.
import subprocess as sp,os,sys,statistics as st
S='/private/tmp/claude-501/s/669670563708/scratchpad'; d={}
env=dict(os.environ,HOME=S+'/fakehome',V2BENCH='daysong',V2RESIZE='1'); V=sys.argv[2:]
for r in range(int(sys.argv[1])):
    k=r%len(V)
    for v in V[k:]+V[:k]:
        o=sp.run([S+'/pbin/pl_'+v,'--render','main:x.png','--size','412x915',S+'/ds-app'],cwd=S,env=env,capture_output=True,text=True)
        x=[int(l.split('\t')[1])/1e3 for l in o.stdout.splitlines() if l.startswith('V2R')]
        if len(x)!=4: print('NO DATA',v,o.stderr[-300:])
        d.setdefault(v,[]).extend(x)
b=st.median(d[V[0]])
for v in V: print(v,'n=%d min=%.0f median=%.0f max=%.0f us  %+.1f%%'%(len(d[v]),min(d[v]),st.median(d[v]),max(d[v]),100*(st.median(d[v])/b-1)))
