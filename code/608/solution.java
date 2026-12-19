class Solver {
    static final long MOD = 1000000007;

    static long inverse(long base) {
        long result = 1;
        for (long e = MOD-2; e > 0; e >>= 1) {
            if ((e & 1) != 0) result = result*base%MOD;
            base = base*base%MOD;
        }
        return result;
    }

    static long solve(int m, long n) {
        int root = (int)Math.sqrt(n);
        long[] low = new long[root+1], high = new long[root+1];
        for (int i = 1; i <= root; ++i) {
            low[i] = i;
            high[i] = n/i%MOD;
        }
        long scale = 1;
        for (int p = 2; p <= m; ++p) {
            int d = 2;
            while (d*d <= p && p%d != 0) ++d;
            if (d*d <= p) continue;
            int e = 0;
            for (int x = m/p; x > 0; x /= p) e += x;
            scale = scale*((e+1)*(e+2)/2)%MOD;
            long weight = e*inverse(e+2)%MOD;

            // Update prefix sums at floor quotients in descending order.
            for (int i = 1; i <= root; ++i) {
                int j = i*p;
                long v = j <= root ? high[j] : low[(int)(n/j)];
                high[i] = (high[i] + MOD - weight*v%MOD)%MOD;
            }
            for (int x = root; x >= p; --x)
                low[x] = (low[x] + MOD - weight*low[x/p]%MOD)%MOD;
        }

        long total = 0;
        for (int i = 1; i <= root; ++i) {
            long extra = (low[i]-low[i-1])*((n/i-root)%MOD);
            total = (total + high[i] + extra)%MOD;
        }
        return (total+MOD)*scale%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(200, 1000000000000L));
    }
}
