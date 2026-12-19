class Solver {
    static long solve(int n, int coins) {
        final int mod = 1000000000;
        long[] count = new long[5], dp = new long[8];
        for (int i = 0; i < 9; ++i)
            count[i/2] += n/9+(i < n%9 ? 1 : 0);
        dp[0] = 1;
        for (int i = 0; i < 2*coins; ++i) {
            long[] next = new long[8];
            for (int v = 0; v < 8; ++v)
                for (int g = 0; g < 5; ++g)
                    next[v] = (next[v]+count[g]*dp[v^g])%mod;
            dp = next;
        }
        long total = 0;
        for (int i = 1; i < 8; ++i) total += dp[i];
        return total%mod;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(10000019, 100));
    }
}
