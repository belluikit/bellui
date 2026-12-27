# ab.py rounds variants... : alternate the variants, print the median of the
# rounds and each variant's change against the first.
import subprocess as sp,sys,os,statistics as st,collections
S='/private/tmp/claude-501/s/669670563708/scratchpad'; what=sys.argv[1]; R=int(sys.argv[2]); V=sys.argv[3:]
d=collections.defaultdict(list); objs={}; wrong=[]
env=dict(os.environ,HOME=S+'/fakehome',V2BENCH='daysong')
for r in range(R):
    for v in (V if r%2==0 else V[::-1]):
        if what=='gal': c,cwd=[S+'/pbin/gal_'+v,'-test.run','TestV2Bench'],S+'/gallery-wt'
        else: c,cwd=[S+'/pbin/pl_'+v,'--render','main:x.png','--size','412x915',S+'/ds-app'],S
        o=sp.run(c,cwd=cwd,env=env,capture_output=True,text=True,timeout=120)
        k=0
        for l in o.stdout.splitlines():
            f=l.split('\t')
            if f[0]=='V2B': d[v,f[1],f[2]].append(int(f[4])/1000); objs[f[1]]=f[3]; k+=1
            if l.startswith('PENDED') and r==0: wrong.append(v+' '+l)
            if 0 and l.startswith('WRONG') and v=='own' and r==0: wrong.append(l)
        if not k: print('NO DATA',v,o.returncode,o.stdout[-300:],o.stderr[-600:])
for m in('static','resize','refresh','burst1','burst5'):
    P=[p for p in objs if all((v,p,m) in d for v in V)]
    base={p:min(d[V[0],p,m]) for p in P}
    print(f'{m:8} screens={len(P)} {V[0]} median={st.median(base.values()):.0f}us', end='')
    for v in V[1:]:
        q=sorted(min(d[v,p,m])/base[p] for p in P)
        print(f' | {v}: median {100*(st.median(q)-1):+.1f}% (range {100*(q[0]-1):+.0f}..{100*(q[-1]-1):+.0f})',end='')
    print()
for m in('wrong-first','late-frames'):
    for v in V:
        x={p:st.median(d[v,p,m]) for p in objs if (v,p,m) in d}
        print(f'{m} {v}: total {sum(x.values()):.0f}, screens>0: {sum(1 for y in x.values() if y)}/{len(x)}', sorted(((int(y),p) for p,y in x.items() if y),reverse=True)[:6])
if what!='gal':
    for k in sorted(d):
        if k[2] in('resize','burst5'): print(k,[round(x) for x in d[k]])
print('\n'.join(wrong[:20]))
