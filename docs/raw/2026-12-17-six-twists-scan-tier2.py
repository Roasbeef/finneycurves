import json, subprocess, math, sys
from concurrent.futures import ThreadPoolExecutor
rows=json.load(open("rows.json"))
named={(384,170937),(384,464289),(384,3474933),(384,225114369),(384,42367239),(512,521577),(512,115401765),(512,314258493)}
sel=[r for r in rows if r["nprime"]>=3 or ((r["k"],r["c"]) in named and (r["b7"] or r["c"] in (3474933,115401765)))]
print(len(sel),"rows selected",file=sys.stderr)
def isprime(n): return subprocess.run(["gp","-q"],input=f"print(ispseudoprime({n}))\n",capture_output=True,text=True).stdout.strip()=="1"
def ecm(n,b1,c):
    out=subprocess.run(["ecm","-q","-one","-c",str(c),str(b1)],input=str(n)+"\n",capture_output=True,text=True).stdout.split()
    fs=[int(x) for x in out if x.isdigit()]
    return fs[0] if fs and 1<fs[0]<n else None
def split(c):
    primes=[]; rest=[]; stack=[c]
    while stack:
        m=stack.pop()
        if isprime(m): primes.append(m); continue
        f=None
        for b1,cv in ((2000,25),(11000,90),(50000,100)):
            f=ecm(m,b1,cv)
            if f: break
        if f: stack+=[f,m//f]
        else: rest.append(m)
    return primes,rest
jobs=[(i,j,t[1]) for i,r in enumerate(sel) for j,t in enumerate(r["tw"]) if not t[2]]
print(len(jobs),"composites",file=sys.stderr)
def job(a):
    i,j,c=a; ps,rs=split(c); return i,j,ps,rs
with ThreadPoolExecutor(4) as ex: res=list(ex.map(job,jobs))
for r in sel: r["ecm"]={}
for i,j,ps,rs in res: sel[i]["ecm"][j]=([str(p) for p in ps],[str(x) for x in rs])
for r in sel:
    r["n"]=str(r["n"]); r["tw"]=[(t[0],str(t[1]),t[2]) for t in r["tw"]]
json.dump(sel,open("tier2.json","w"))
