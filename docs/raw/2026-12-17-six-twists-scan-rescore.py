import json, math, collections
from cost import cost
# five reference curves, from the earlier deep run
cur=json.load(open("../cls.json")); deep={(n,j):(ps,rs) for n,j,ps,rs in json.load(open("../deep.json"))}
print("== reference curves")
for name,v in cur.items():
    facs=[]
    for j,b,N,ps,cs in v:
        ps=[int(p) for p in ps]+([int(p) for p in deep[(name,j)][0]] if (name,j) in deep else [])
        if j>=2: facs.append(dict(collections.Counter(ps)))
    b=cost(int(v[0][2]),facs); print(f"{name}\t2^{b[0]:.1f}\t{b[1]}\t{b[2]}")
sel=json.load(open("tier2.json"))
def sm(s): return {} if s=="1" else {int(x.split("^")[0]):int(x.split("^")[1]) for x in s.split(".")}
out=[]
for r in sel:
    facs=[]; left=[]; desc=[]
    for j,(s,cof,isp) in enumerate(r["tw"]):
        f=dict(sm(s)); cof=int(cof); d=s.replace("^1.",".").replace(".", " * ")
        if d.endswith("^1"): d=d[:-2]
        if isp:
            if cof>1: f[cof]=1; d+=f" * P{cof.bit_length()}"
        else:
            ps,rs=r["ecm"][str(j)]
            for p in sorted(map(int,ps)): f[p]=f.get(p,0)+1; d+=f" * {p}" if p.bit_length()<=100 else f" * P{p.bit_length()}"
            for c in rs: left.append(int(c).bit_length()); d+=f" * C{int(c).bit_length()}"
        facs.append(f); desc.append(d)
    out.append((r["k"],r["c"],r["p4"],r["b"],r["b7"],r["nprime"],cost(int(r["n"]),facs),left,desc))
out.sort()
open("scored.tsv","w").write("k\tc\tp%4\tbmin\tb7\tprime_cofactors\tresolved\tcost_log2\tpowers_used\tlargest_bits\tunfactored_bits\tquadratic\ttwist3\ttwist4\ttwist5\ttwist6\n"+"".join(
  f"{k}\t{c}\t{p4}\t{b}\t{str(b7).lower()}\t{npr}\t{str(not left).lower()}\t{best[0]:.1f}\t{best[1]}\t{best[2]}\t{','.join(map(str,left)) or '-'}\t"+"\t".join(desc)+"\n" for k,c,p4,b,b7,npr,best,left,desc in out))
for k in (384,512):
    R=sorted([o for o in out if o[0]==k and not o[7]],key=lambda o:-o[6][0])
    print(f"== {k}: resolved rows {len(R)} of {sum(1 for o in out if o[0]==k)}")
    for o in R: print(f"  c={o[1]:>11} p%4={o[2]} bmin={o[3]:>2} b7={o[4]!s:5} cost=2^{o[6][0]:.1f} used={o[6][1]} largest={o[6][2]}  quad: {o[8][0]}")
for o in out:
    if o[1] in (326392185,462796353,225114369,314258493): print(o[0],o[1],f"2^{o[6][0]:.1f}",o[7],*["\n    "+d for d in o[8]])
