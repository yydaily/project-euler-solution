class Solver {
    static final long mod = 1000000007;

    static long independent(int first, int peak, int last) {
        if (first < 1 || last > peak) return 1;
        int width = first;
        long[] dp = new long[1 << width];
        for (int m = 0; m < (1 << width); ++m)
            if ((m & (m << 1)) == 0) dp[m] = 1;
        // Mirror the two halves around their common middle row.
        int steps = first == last ? peak-first : 2*peak-first-last;
        for (int step = 1; step <= steps; ++step) {
            // Sum dp over every subset of each available mask.
            for (int bit = 1; bit < (1 << width); bit *= 2)
                for (int m = 0; m < (1 << width); ++m)
                    if ((m & bit) != 0) dp[m] += dp[m^bit];
            int next = width+(step <= peak-first ? 1 : -1);
            long[] row = new long[1 << next];
            for (int m = 0; m < (1 << next); ++m) {
                if ((m & (m << 1)) != 0) continue;
                int blocked = m | (next > width ? m >> 1 : m << 1);
                row[m] = dp[(~blocked) & ((1 << width)-1)]%mod;
            }
            dp = row;
            width = next;
        }
        long sum = 0;
        for (long v : dp) sum += first == last ? v*v%mod : v;
        return sum%mod;
    }

    static long[][] memo = new long[11][11];

    static long peel(int u, int v) {
        if (memo[u][v] != 0) return memo[u][v];
        if (v == 0) return memo[u][v] = independent(u,2*u-1,u);
        long total = u == 1 && v == 1 ? 1 : 0;
        for (int w = 0; w < u; ++w) {
            long corner = independent(u-2,u-2,w);
            long term = peel(v,w);
            for (int i = 0; i < 6; ++i) term = term*corner%mod;
            total += term;
        }
        return memo[u][v] = total%mod;
    }

    static long solve(int n) {
        return (2*peel(n,n)-(n == 1 ? 1 : 0)+mod)%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10));
    }
}
