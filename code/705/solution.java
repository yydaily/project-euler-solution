class Solver {
    static long solve(int n) {
        final long mod = 1000000007, inverse144 = 506944448;
        boolean[] composite = new boolean[n];
        for (int p = 2; p*p < n; ++p)
            if (!composite[p])
                for (int j = p*p; j < n; j += p) composite[j] = true;

        // A pair weight is 144 times the probability of an inversion.
        int[] choices = new int[10]; int[][] weight = new int[10][10];
        for (int a = 1; a <= 9; ++a)
            for (int u = 1; u <= a; ++u)
                if (a%u == 0) ++choices[a];
        for (int a = 1; a <= 9; ++a)
            for (int b = 1; b <= 9; ++b)
                for (int u = 2; u <= a; ++u)
                    for (int v = 1; v < u; ++v)
                        if (a%u == 0 && b%v == 0)
                            weight[a][b] += 144/(choices[a]*choices[b]);

        long[] right = new long[10];
        long ways = 1, scaled = 0;
        for (int p = n-1; p >= 2; --p) {
            if (composite[p]) continue;
            for (int x = p; x > 0; x /= 10) {
                int d = x%10;
                if (d == 0) continue;
                for (int b = 1; b <= 9; ++b) scaled += weight[d][b]*right[b];
                ++right[d];
                ways = ways*choices[d] % mod;
            }
        }
        return scaled%mod*ways%mod*inverse144%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
