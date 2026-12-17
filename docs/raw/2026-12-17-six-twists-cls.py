import json, subprocess, math
out=json.load(open("fac.json"))
vals=sorted({x for o in out for x in o[5]})
r=subprocess.run(["gp","-q"],input="".join(f"print(isprime({v}))\n" for v in vals),capture_output=True,text=True).stdout.split()
pr=dict(zip(vals,[x=="1" for x in r]))
cur={}
for name,j,b,N,small,rest in out:
    primes=small+[x for x in rest if pr[x]]
    comp=[x for x in rest if not pr[x]]
    assert math.prod(primes)*math.prod(comp)==N
    cur.setdefault(name,[]).append((j,b,N,sorted(primes),comp))
    fs=" * ".join(str(p) if p.bit_length()<=64 else f"P{p.bit_length()}" for p in sorted(primes))
    print(f"{name} #{j} b'={b}: {fs}" + ("" if not comp else " * " + " * ".join(f"C{c.bit_length()}" for c in comp)))
json.dump({k:[(j,b,str(N),[str(p) for p in ps],[str(c) for c in cs]) for j,b,N,ps,cs in v] for k,v in cur.items()},open("cls.json","w"))
# attack cost model: attacker uses distinct primes l (from wrong twists, j>=2) with l <= 2^B;
# learns k mod prod(l). Online/offline cost ~ sum sqrt(l) (or sum l if only a hash of the shared point is seen);
# remaining: kangaroo sqrt(n / prod).
for name,v in cur.items():
    n=v[0][2]
    ls=sorted({p for j,b,N,ps,cs in v if j>=2 for p in ps if p.bit_length()<=128})
    best=None
    for model in ("sqrt","linear"):
        best=None
        for k in range(len(ls)+1):
            use=ls[:k]; M=math.prod(use)
            rem=max(0.0,(math.log2(n)-math.log2(M))/2) if M<n else 0.0
            sub=sum((math.sqrt(l) if model=="sqrt" else l/2) for l in use)
            tot=math.log2(2**rem+sub) if rem<1000 else rem
            if best is None or tot<best[0]: best=(tot,k,math.log2(M),use[-1].bit_length() if use else 0)
        print(f"{name}: model={model} cost=2^{best[0]:.1f} using {best[1]} primes (product {best[2]:.0f} bits, largest {best[3]} bits)")
