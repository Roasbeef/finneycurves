chk(name, p, b0, n) = {
  my(t, v, trs, E, P, seen = vector(6), cnt = 0, b);
  if (n == 0, n = ellcard(ellinit([0,Mod(b0,p)])));
  if (!isprime(n), error("n not prime"));
  t = p+1-n; v = sqrtint((4*p - t^2)/3);
  if (t^2 + 3*v^2 != 4*p, error("cm"));
  trs = [t, -t, (t+3*v)/2, -(t+3*v)/2, (t-3*v)/2, -(t-3*v)/2];
  b = 1;
  while (cnt < 6,
    b++; E = ellinit([0, Mod(b,p)]);
    for (j = 1, 6, my(ok=1); for(r=1,2, P = random(E); if (ellmul(E, P, p+1-trs[j]) != [0], ok=0)); if (ok && !seen[j], seen[j] = b; cnt++)));
  for (j = 1, 6, print(name, " ", j, " ", seen[j], " ", p+1-trs[j]));
}
chk("finney384", 2^384-225114369, 7, 0xfffffffffffffffffffffffffffffffffffffffffffffffe267ad6b9071c17330362ea374cbd1d5136432c91592e0c71);
chk("finney512", 2^512-314258493, 7, 0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffedd2794cdfcf7475fffe2f922d0c8587e7602d68aa9a8c11986d52c874fa9b077);
chk("secp256k1", 2^256-2^32-977, 7, 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141);
chk("bk383", 2^383-1694677, 14, 0);
chk("bk511", 2^511-66464101, 3, 0);
