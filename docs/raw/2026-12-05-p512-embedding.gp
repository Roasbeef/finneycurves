p = 2^512 - 314258493;
n = 0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffedd2794cdfcf7475fffe2f922d0c8587e7602d68aa9a8c11986d52c874fa9b077;
f = factor(n-1);
print("factorization of n-1:"); for(i=1,#f~, print("  ", f[i,1], " ^ ", f[i,2], "  (", #binary(f[i,1]), " bits, proved prime: ", isprime(f[i,1]), ")"));
print("product check: ", factorback(f)==n-1);
ok = 1; for(i=1,#f~, r = Mod(p,n)^((n-1)/f[i,1]); if(r==1, ok=0; print("  p^((n-1)/", f[i,1], ") = 1")));
print("p^(n-1) = 1 mod n: ", Mod(p,n)^(n-1)==1);
print("p is a primitive root mod n (embedding degree = n-1): ", ok);
print("znorder(p mod n) == n-1: ", znorder(Mod(p,n), f)==n-1);
quit
