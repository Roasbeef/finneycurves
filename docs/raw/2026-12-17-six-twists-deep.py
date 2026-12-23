import json, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
cur=json.load(open("cls.json"))
def isprime(n): return subprocess.run(["gp","-q"],input=f"print(isprime({n}))\n",capture_output=True,text=True).stdout.strip()=="1"
def ecm(n,b1,c):
    out=subprocess.run(["ecm","-q","-one","-c",str(c),str(b1)],input=str(n)+"\n",capture_output=True,text=True).stdout.split()
    fs=[int(x) for x in out if x.isdigit()]
    return fs[0] if fs and 1<fs[0]<n else None
def job(a):
    name,j,c=a; primes=[]; rest=[]; stack=[c]
    while stack:
        m=stack.pop()
        if isprime(m): primes.append(m); continue
        f=ecm(m,250000,450)
        if f: stack+=[f,m//f]
        else: rest.append(m)
    print(name,j,"primes",[(p.bit_length(),p) for p in sorted(primes)],"left",[r.bit_length() for r in rest],flush=True)
    return name,j,[str(p) for p in primes],[str(r) for r in rest]
jobs=[(n,j,int(c)) for n in ("finney384","finney512","bk511") for j,b,N,ps,cs in cur[n] for c in cs]
with ThreadPoolExecutor(4) as ex: out=list(ex.map(job,jobs))
json.dump(out,open("deep.json","w"))
