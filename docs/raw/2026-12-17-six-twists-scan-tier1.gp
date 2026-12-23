\\ For one scan row, print the five wrong-twist orders split into
\\ (factors below 2^20) and the remaining cofactor with a primality flag.
row(k, c, bmin) = {
  my(p = 2^k - c, n = ellcard(ellinit([0, Mod(bmin, p)])), t, v, trs, s);
  if (!ispseudoprime(n), print("ERR ", k, " ", c, " ", bmin); return);
  t = p + 1 - n; v = sqrtint((4*p - t^2)/3);
  if (t^2 + 3*v^2 != 4*p, print("ERR ", k, " ", c, " ", bmin); return);
  trs = [-t, (t+3*v)/2, -(t+3*v)/2, (t-3*v)/2, -(t-3*v)/2];
  s = Str(k, "\t", c, "\t", bmin, "\t", n);
  for (i = 1, 5,
    my(N = p + 1 - trs[i], f = factor(N, 2^20), m = matsize(f)[1], cof = 1, sm = "");
    for (j = 1, m, if (f[j,1] < 2^20, sm = Str(sm, if(sm=="","","."), f[j,1], "^", f[j,2]), cof *= f[j,1]^f[j,2]));
    s = Str(s, "\t", if(sm=="","1",sm), "\t", cof, "\t", if(cof==1, 1, ispseudoprime(cof))));
  print(s);
}
