class Solver {
    static final long mod = 999676999;

    static long solve(int n) {
        int[] spf = new int[n+1];
        for (int p = 2; p*p <= n; ++p)
            if (spf[p] == 0)
                for (int j = p*p; j <= n; j += p)
                    if (spf[j] == 0) spf[j] = p;

        long[] d = new long[n+1], dp = new long[n+1];
        dp[0] = 1;
        for (int k = 1; k <= n; ++k) {
            int p = spf[k];
            d[k] = p == 0 ? 1 : k/p + p*d[k/p];
            // Increasing order permits repeated parts.
            for (int j = k; j <= n; ++j)
                dp[j] = (dp[j] + d[k]*dp[j-k])%mod;
        }
        long total = 0;
        for (int j = 1; j <= n; ++j) total += dp[j];
        return total%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(50000));
    }
}
