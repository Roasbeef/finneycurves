import math
def cost(n, facs):
    """facs: list of dicts {prime: exponent}, one per wrong twist. Attacker-favourable model:
    each odd prime power l^e is fully usable at cost e*sqrt(l); for 2 one factor is dropped
    when 4 divides the order (full 2-torsion). Returns (log2 cost, prime powers used, largest prime bits)."""
    pw={}
    for f in facs:
        for l,e in f.items():
            if l==2: e=e-1 if e>=2 else e
            if e>0: pw[l]=max(pw.get(l,0),e)
    items=sorted(pw.items()); best=None
    for k in range(len(items)+1):
        M=math.prod(l**e for l,e in items[:k])
        if M>n: break
        tot=math.log2(2**((math.log2(n)-math.log2(M))/2)+sum(e*math.sqrt(l) for l,e in items[:k]))
        if best is None or tot<best[0]: best=(tot,k,items[k-1][0].bit_length() if k else 0)
    return best
