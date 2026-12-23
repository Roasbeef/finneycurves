import csv, collections, math, json
D="/home/user/finneycurves/docs/raw/data/"
meta={}
for f,k in (("p384-c-upto-1e8.tsv",384),("p384-c-1e8-to-1e9-pmod4-3.tsv",384),("p512-c-upto-1e9-pmod4-3.tsv",512)):
    for r in csv.DictReader(open(D+f),delimiter="\t"):
        if r["n<p"]=="true": meta[(k,int(r["c"]),int(r["bmin"]))]=(int(r["p%4"]),r["b7"]=="true")
rows=[]
for line in open("tier1.tsv"):
    a=line.rstrip("\n").split("\t"); k,c,b=int(a[0]),int(a[1]),int(a[2])
    tw=[(a[4+3*i],int(a[5+3*i]),a[6+3*i]=="1") for i in range(5)]
    def small(s): return 1 if s=="1" else math.prod(int(x.split("^")[0])**int(x.split("^")[1]) for x in s.split("."))
    rows.append(dict(k=k,c=c,b=b,n=int(a[3]),p4=meta[(k,c,b)][0],b7=meta[(k,c,b)][1],tw=tw,
        nprime=sum(t[2] for t in tw), nprime4=sum(t[2] for t in tw[1:]), hbits=sum(math.log2(small(t[0])) for t in tw)))
json.dump(rows,open("rows.json","w"))
for k in (384,512):
    R=[r for r in rows if r["k"]==k]
    print(k,"rows",len(R),"| prime cofactors among all five wrong twists:",sorted(collections.Counter(r["nprime"] for r in R).items()))
    print("   among the four non-quadratic:",sorted(collections.Counter(r["nprime4"] for r in R).items()))
    for r in sorted([r for r in R if r["nprime"]>=4],key=lambda r:r["c"]):
        print("   ",r["c"],"p%4=",r["p4"],"bmin",r["b"],"b7",r["b7"],"nprime",r["nprime"],[ (t[0],t[1].bit_length(),t[2]) for t in r["tw"]])
