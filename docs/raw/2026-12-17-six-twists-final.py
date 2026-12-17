import json, math
cur=json.load(open("cls.json")); deep=json.load(open("deep.json"))
d={(n,j):(ps,rs) for n,j,ps,rs in deep}
for name,v in cur.items():
    print("==",name)
    allp=[]
    for j,b,N,ps,cs in v:
        ps=[int(p) for p in ps]; cs=[int(c) for c in cs]
        if (name,j) in d:
            ps+= [int(p) for p in d[(name,j)][0]]; cs=[int(c) for c in d[(name,j)][1]]
        ps.sort(); assert math.prod(ps)*math.prod(cs)==int(N)
        if j>=2: allp+=ps
        print(f"twist {j}  first b' = {b}\n  order = {N}\n  = "+" * ".join([str(p) if p.bit_length()<=100 else f"P{p.bit_length()}" for p in ps]+[f"C{c.bit_length()}" for c in cs]))
    n=int(v[0][2]); ls=sorted(set(allp)); best=None
    for k in range(len(ls)+1):
        M=math.prod(ls[:k]); 
        if M>n: break
        tot=math.log2(2**((math.log2(n)-math.log2(M))/2)+sum(math.sqrt(l) for l in ls[:k]))
        if best is None or tot<best[0]: best=(tot,k,math.log2(M),ls[k-1].bit_length() if k else 0)
    print(f"estimated invalid-curve cost with known factors: 2^{best[0]:.1f}, {best[1]} distinct primes, product {best[2]:.0f} bits, largest {best[3]} bits")
