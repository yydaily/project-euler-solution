class Solver {
    static long visible(int n) {
        if (n < 2) return n;
        // Sieve small totients, then turn them into prefix sums.
        int bound = (int) Math.pow(n, 2.0 / 3);
        long[] small = new long[bound + 1];
        for (int k = 1; k <= bound; ++k) small[k] = k;
        for (int p = 2; p <= bound; ++p) {
            if (small[p] == p) {
                for (int k = p; k <= bound; k += p) small[k] -= small[k] / p;
            }
        }
        for (int k = 2; k <= bound; ++k) small[k] += small[k - 1];

        // large[d] stores F(n / d). Each dependency d*left is already known.
        long[] large = new long[n / (bound + 1) + 1];
        for (int d = n / (bound + 1); d > 0; --d) {
            int m = n / d;
            long total = 1L * m * (m + 1) / 2;
            for (int left = 2; left <= m; ) {
                int q = m / left, right = m / q;
                long value = q <= bound ? small[q] : large[d * left];
                total -= (right - left + 1) * value;
                left = right + 1;
            }
            large[d] = total;
        }
        return large[1];
    }

    static long hidden(int n) {
        return 6 * (1L * n * (n + 1) / 2 - visible(n));
    }

    public static void main(String[] args) {
        System.out.println(hidden(100000000));
    }
}
