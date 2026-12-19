class Solver {
    static final long MOD = 1000000000;

    static long initial(long x) {
        long a = x, b = x+1;
        if (a%2 == 0) a /= 2;
        else b /= 2;
        long triangle = (a%MOD)*(b%MOD)%MOD;
        return (triangle*triangle + MOD-1)%MOD;
    }

    static long solve(long limit) {
        int root = (int)Math.sqrt(limit);
        long[] low = new long[root+1], high = new long[root+1];
        for (int i = 1; i <= root; ++i) {
            low[i] = initial(i);
            high[i] = initial(limit/i);
        }

        for (int p = 2; p <= root; ++p) {
            long before = low[p-1];
            if (low[p] == before) continue;
            long square = (long)p*p, cube = square*p%MOD;
            for (int i = 1; i <= root && i <= limit/square; ++i) {
                long j = (long)i*p;
                long value = j <= root ? high[(int)j] : low[(int)(limit/j)];
                high[i] = (high[i] + MOD - cube*(value-before)%MOD)%MOD;
            }
            for (int x = root; x >= square; --x)
                low[x] = (low[x] + MOD - cube*(low[x/p]-before)%MOD)%MOD;
        }

        long total = 0;
        for (int p = 2; p <= root; ++p)
            if (low[p] != low[p-1])
                total = (total + ((long)p*p*p%MOD)*(high[p]-low[p]))%MOD;
        return (total + MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(1000000000000L));
    }
}
