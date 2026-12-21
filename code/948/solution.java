class Solver {
    static long solve(int n) {
        long[] dp = new long[n+1];
        dp[0] = 1;
        for (int len = 0; len < n-2; ++len) {
            long[] next = new long[n+1];
            for (int h = 0; h <= len; ++h) {
                next[h+1] += dp[h];
                if (h > 0) next[h-1] += dp[h];
            }
            dp = next;
        }
        long paths = 0;
        for (long x : dp) paths += x;
        return (1L << n) - 4*paths + dp[0];
    }

    public static void main(String[] args) {
        System.out.println(solve(60));
    }
}
