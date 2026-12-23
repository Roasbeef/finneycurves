import subprocess, sys, json
from concurrent.futures import ThreadPoolExecutor
def gp(expr):
    return subprocess.run(["gp","-q"],input=expr+"\n",capture_output=True,text=True).stdout.strip()
def isprime(n):
    return gp(f"ispseudoprime({n})")=="1"
def ecm(n, b1, curves):
    out = subprocess.run(["ecm","-q","-one","-c",str(curves),str(b1)],input=str(n)+"\n",capture_output=True,text=True).stdout.split()
    fs=[int(x) for x in out if x.isdigit()]
    return fs[0] if fs and 1<fs[0]<n else None
def factor(n):
    res=[]
    # trial division
    s=gp(f"f=factor({n},10^7);print(Vec(f[,1]));print(Vec(f[,2]))").splitlines()
    ps=eval(s[0]); es=eval(s[1])
    stack=[]
    for p,e in zip(ps,es):
        if p<10**7: res+= [p]*e
        else: stack+=[p]*e
    rest=[]
    while stack:
        m=stack.pop()
        if isprime(m): res.append(m); continue
        f=None
        for b1,c in ((2000,30),(11000,90),(50000,300)):
            f=ecm(m,b1,c)
            if f: break
        if f: stack+=[f,m//f]
        else: rest.append(m)
    return sorted(res),rest
def job(line):
    name,j,b,N=line.split(); N=int(N)
    r,rest=factor(N)
    return name,int(j),int(b),N,r,rest
lines=open("orders.txt").read().splitlines()
with ThreadPoolExecutor(8) as ex:
    out=list(ex.map(job,lines))
json.dump(out,open("fac.json","w"))
for name,j,b,N,r,rest in out:
    small=[p for p in r if p.bit_length()<=100]
    big=[p.bit_length() for p in r if p.bit_length()>100]
    print(name,j,"b'=",b,"small:",small,"bigprimes(bits):",big,"unfactored composite(bits):",[x.bit_length() for x in rest])
