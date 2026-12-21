class Solver {
    static final long MOD = 1000000007;

    static long tri(long n) {
        long x = n % MOD;
        return x * (x + 1) / 2 % MOD;
    }

    static long squares(long n) {
        return tri(n) * (2 * (n % MOD) + 1) % MOD * 333333336 % MOD;
    }

    // Three adjacent entries hold the weighted totient sums of degrees 0, 1, 2.
    static long solve(long m, long n) {
        int b = 15000000;
        int mid = b + (int)(m / (b + 1));
        int size = 3 * (mid + (int)(n / (b + 1)) + 1);
        int[] f = new int[size];
        for (int i = 1; i <= b; ++i) f[3*i] = i;
        for (int p = 2; p <= b; ++p) {
            if (f[3*p] == p) {
                for (int j = 3*p; j <= 3*b; j += 3*p) f[j] -= f[j] / p;
            }
        }
        for (int i = 1; i <= b; ++i) {
            long term = f[3*i];
            for (int j = 3*i; j < 3*i+3; ++j) {
                f[j] = (int)((f[j-3] + term) % MOD);
                term = term * i % MOD;
            }
        }
        for (int side = 0; side < 2; ++side) {
            long base = side == 0 ? m : n;
            int offset = side == 0 ? b : mid;
            for (int i = (int)(base / (b + 1)); i > 0; --i) {
                long t = base / i;
                long a = tri(t), c = squares(t), e = a * a % MOD;
                long prev1 = 1, prev2 = 1;
                for (long l = 2; l <= t; ) {
                    long q = t / l, r = t / q;
                    int j = 3 * (int)(q <= b ? q : offset + i*l);
                    long s1 = tri(r), s2 = squares(r);
                    a = (a - (r-l+1) % MOD * f[j]) % MOD;
                    c = (c - (s1-prev1) * f[j+1]) % MOD;
                    e = (e - (s2-prev2) * f[j+2]) % MOD;
                    l = r + 1;
                    prev1 = s1;
                    prev2 = s2;
                }
                int pos = 3 * (offset + i);
                f[pos] = (int)((a + MOD) % MOD);
                f[pos+1] = (int)((c + MOD) % MOD);
                f[pos+2] = (int)((e + MOD) % MOD);
            }
        }

        long x = m % MOD * tri(m-1) % MOD - squares(m-1);
        long y = n % MOD * tri(n-1) % MOD - squares(n-1);
        long ans = (x*y + x*tri(n-1) + y*tri(m-1)) % MOD;
        int prev = 0;
        for (long l = 1; l <= m && l <= n; ) {
            long u = m / l, v = n / l;
            long r = Math.min(m / u, n / v);
            int j = 3 * (int)(r <= b ? r : (r == m / u ? b + u : mid + v));
            long a = m % MOD * (u % MOD) % MOD, c = n % MOD * (v % MOD) % MOD;
            long d = tri(u), e = tri(v);
            ans -= a*c % MOD * (f[j] - f[prev]);
            ans += (a*e + c*d) % MOD * (f[j+1] - f[prev+1]);
            ans -= d*e % MOD * (f[j+2] - f[prev+2]);
            ans %= MOD;
            l = r + 1;
            prev = j;
        }
        return (ans + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(123400000000L, 234500000000L));
    }
}
