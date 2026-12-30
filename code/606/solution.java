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
        int[] low = new int[root+1], high = new int[root+1];
        for (int i = 1; i <= root; ++i) {
            low[i] = (int)initial(i);
            high[i] = (int)initial(limit/i);
        }

        // A high denominator can contain at most one already processed prime.
        int[] active = new int[root];
        boolean[] used = new boolean[root+1];
        int size = 0;
        for (int i = 2; i <= root; i++) active[size++] = i;
        for (int p = 2; p <= root; ++p) {
            long before = low[p-1];
            if (low[p] == before) continue;
            long square = (long)p*p, cube = square*p%MOD;
            int keep = 0;
            long end = limit/square;
            for (int t = 0; t < size; t++) {
                int i = active[t];
                if (i > end) break;
                if (i%p == 0) {
                    if (used[i] || (i/p)%p == 0) continue;
                    used[i] = true;
                }
                active[keep++] = i;
                long j = (long)i*p;
                long value = j <= root ? high[(int)j] : low[(int)(limit/j)];
                high[i] = (int)((high[i] + MOD - cube*(value-before)%MOD)%MOD);
            }
            size = keep;
            for (int x = root; x >= square; --x)
                low[x] = (int)((low[x] + MOD - cube*(low[x/p]-before)%MOD)%MOD);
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
