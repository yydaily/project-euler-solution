class Solver {
    static final long mod = 999676999;

    static long solve(int n) {
        int[] spf = new int[n+1];
        for (int p = 2; p*p <= n; ++p)
            if (spf[p] == 0)
                for (int j = p*p; j <= n; j += p)
                    if (spf[j] == 0) spf[j] = p;

        long[] d = new long[n+1], prefix = new long[n];
        java.util.Arrays.fill(prefix, 1);
        long total = 0;
        for (int k = 1; k <= n; ++k) {
            int p = spf[k];
            d[k] = p == 0 ? 1 : k/p + p*d[k/p];
            // Remove one largest part k. Only prefix sums through n-k are needed.
            for (int j = k; j <= n-k; ++j)
                prefix[j] = (prefix[j] + d[k]*prefix[j-k])%mod;
            total += d[k]*prefix[n-k]%mod;
        }
        return total%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(50000));
    }
}
