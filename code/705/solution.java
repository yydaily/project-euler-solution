class Solver {
    static long solve(int n) {
        final long mod = 1000000007, inverse144 = 506944448;
        int root = (int)Math.sqrt(n);
        boolean[] small = new boolean[root+1];
        for (int p = 2; p*p <= root; ++p)
            if (!small[p])
                for (int j = p*p; j <= root; j += p) small[j] = true;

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

        int size = Math.max(65536, root);
        boolean[] composite = new boolean[size];
        long[] right = new long[10];
        long scaled = 0;
        for (int high = n; high > 2; high -= size) {
            int low = Math.max(2, high-size), length = high-low;
            java.util.Arrays.fill(composite, 0, length, false);
            for (int p = 2; p*p < high; ++p) {
                if (small[p]) continue;
                int start = Math.max(p*p-low, (p-low%p)%p);
                for (int j = start; j < length; j += p) composite[j] = true;
            }
            for (int k = length-1; k >= 0; --k) {
                if (composite[k]) continue;
                for (int x = low+k; x > 0; x /= 10) {
                    int d = x%10;
                    if (d == 0) continue;
                    for (int b = 1; b <= 9; ++b) scaled += weight[d][b]*right[b];
                    ++right[d];
                }
            }
        }
        long ways = 1;
        for (int d = 1; d <= 9; ++d) {
            long value = choices[d];
            for (long count = right[d]; count > 0; count /= 2) {
                if (count%2 == 1) ways = ways*value%mod;
                value = value*value%mod;
            }
        }
        return scaled%mod*ways%mod*inverse144%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
