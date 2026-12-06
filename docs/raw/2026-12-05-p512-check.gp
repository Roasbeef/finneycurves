p = 2^512 - 314258493;
n = 0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffedd2794cdfcf7475fffe2f922d0c8587e7602d68aa9a8c11986d52c874fa9b077;
print("p prime (proved): ", isprime(p), "  n prime (proved): ", isprime(n));
print("p mod 12 = ", p%12, "  p mod 8 = ", p%8);
E = ellinit([0,7], p);
G = [Mod(2,p), sqrt(Mod(15,p))];
print("G on curve: ", ellisoncurve(E,G), "  n*G = O: ", ellmul(E,G,n)==[0]);
print("n in Hasse interval: ", abs(p+1-n) <= 2*sqrtint(p), "  n > 4*sqrt(p): ", n > 4*sqrtint(p)+4);
t = p+1-n; nt = p+1+t; m = nt/3;
print("twist = 3*m, m integer: ", denominator(m)==1, "  m prime (proved): ", isprime(m), "  bits ", #binary(m));
\\ twist as y^2 = x^3 + 7*d^3 for a non-residue d
d = Mod(-1,p); Et = ellinit([0,7*d^3], p); P = random(Et);
print("twist point * 3m = O: ", ellmul(Et,P,nt)==[0], "  twist is not E: ", ellmul(Et,P,n)!=[0]);
print("ellcard(E) == n: ", ellcard(E)==n);
\\ partner
F = ellinit([0,7], n); Q = random(F);
print("partner y^2=x^3+7 over F_n: p*Q = O: ", ellmul(F,Q,p)==[0]);
\\ six orders small factors
g = 2; while(Mod(g,p)^((p-1)/2)==1 || Mod(g,p)^((p-1)/3)==1, g++); print("sextic non-residue g = ", g);
for(i=0,5, o = ellcard(ellinit([0,7*g^i],p)); f = factor(o, 10^6); print("order ", i, ": ", if(isprime(o), "prime", Str(f[1..max(1,#f~-1),1]~, " * cofactor"))));
\\ embedding degree: small factors of n-1
f = factor(n-1, 10^7); print("n-1 small factors: ", f[,1]~[1..#f~-1], " rest bits ", #binary(f[#f~,1]), " rest prime ", ispseudoprime(f[#f~,1]));
