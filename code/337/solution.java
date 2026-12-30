class Solver {
    static final int MOD = 100000000;

    static int solve(int n) {
        if (n < 6) return 0;
        int[] phi = new int[n + 1];
        for (int i = 1; i <= n; ++i) phi[i] = i;
        for (int p = 2; p <= n; ++p) {
            if (phi[p] != p) continue;
            for (int i = p; i <= n; i += p) phi[i] -= phi[i] / p;
        }

        // phi(i) < i, so the processed part of phi can store the prefix sums.
        int[] prefix = phi;
        for (int i = 0; i < 6; ++i) prefix[i] = 0;
        // Every totient here is even. Store the index phi(i)/2.
        long[] tree = new long[n / 2 + 1];
        prefix[6] = 1;
        for (int k = 1; k <= n / 2; k *= 2) tree[k] = 1;
        for (int i = 7; i <= n; ++i) {
            int v = phi[i], pos = v / 2;
            // Count endings with smaller totient, excluding all indices <= v.
            long ways = MOD - prefix[v];
            for (int k = pos - 1; k > 0; k &= k - 1) ways += tree[k];
            ways %= MOD;
            prefix[i] = (prefix[i - 1] + (int) ways) % MOD;
            for (int k = pos; k <= n / 2; k += k & -k) tree[k] += ways;
        }
        return prefix[n];
    }

    public static void main(String[] args) {
        System.out.println(solve(20000000));
    }
}
