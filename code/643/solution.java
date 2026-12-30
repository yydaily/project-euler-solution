class Solver {
    static final int MOD = 1000000007;

    static long triangle(long x) {
        x %= MOD;
        return x*(x+1)/2 % MOD;
    }

    static long solve(long n) {
        n /= 2;
        int cutoff = n < 2000000 ? (int)n : 2000000;
        int[] small = new int[cutoff+1];
        for (int i = 1; i <= cutoff; ++i) small[i] = i;
        for (int p = 2; p <= cutoff; ++p)
            if (small[p] == p)
                for (int i = p; i <= cutoff; i += p) small[i] -= small[i]/p;
        for (int i = 1; i <= cutoff; ++i) small[i] = (small[i]+small[i-1]) % MOD;

        int last = (int)(n/(cutoff+1));
        long[] large = new long[last+1];
        for (int i = last; i >= 1; --i) {
            long x = n/i, value = triangle(x)-x;
            // Both halves of the hyperbola use the same quotient x/d.
            int d = 2;
            for (; (long)d*d <= x; ++d) {
                long q = x/d;
                long prefix = q <= cutoff ? small[(int)q] : large[i*d];
                long phi = small[d]-small[d-1];
                if (phi < 0) phi += MOD;
                value -= prefix+q*phi;
            }
            value += (long)(d-1)*small[d-1];
            large[i] = (value%MOD+MOD)%MOD;
        }

        long total = 0;
        for (long divisor = 1; divisor <= n; divisor *= 2) {
            long q = n/divisor;
            long prefix = q <= cutoff ? small[(int)q] : large[(int)divisor];
            total += prefix-1;
        }
        return (total%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000L));
    }
}
