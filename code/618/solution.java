class Solver {
    static long solve(int last) {
        final int mod = 1000000000;
        int[] fib = new int[last+1];
        fib[1] = 1;
        for (int k = 2; k <= last; ++k) fib[k] = fib[k-1]+fib[k-2];

        int n = fib[last];
        boolean[] composite = new boolean[n+1];
        long[] dp = new long[n+1];
        dp[0] = 1;
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            if (p <= n/p)
                for (int j = p*p; j <= n; j += p) composite[j] = true;
            // Above n-p only the requested sums can still matter.
            for (int j = p; j <= n-p; ++j)
                dp[j] = (dp[j]+p*dp[j-p]) % mod;
            for (int k = last; k >= 2 && fib[k] > n-p && fib[k] >= p; --k) {
                int j = fib[k];
                dp[j] = (dp[j]+p*dp[j-p]) % mod;
            }
        }
        long answer = 0;
        for (int k = 2; k <= last; ++k) answer += dp[fib[k]];
        return answer % mod;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(24));
    }
}
