class Solver {
    static long count(long limit) {
        long cap = (long)Math.sqrt(limit);
        int bound = (int)Math.sqrt(cap);
        int[] factor = new int[bound + 1], blocked = new int[bound + 1];
        for (int p = 2; p <= bound; ++p) {
            if (factor[p] != 0) continue;
            for (int k = p; k <= bound; k += p) factor[k] = p;
        }

        long total = 0;
        for (int m = 1; m <= bound; ++m) {
            int last = Math.min(2 * m - 1, (int)Math.sqrt(cap - m * m));
            for (int k = m; k > 1;) {
                int p = factor[k];
                for (int n = p; n <= last; n += p) blocked[n] = m;
                while (k % p == 0) k /= p;
            }
            // The strict ratio bounds give 3n < m or m < n < 2m.
            for (int band = 0; band < 2; ++band) {
                int first = band == 0 ? 1 + m % 2 : m + 1;
                int end = band == 0 ? Math.min(last, (m - 1) / 3) : last;
                for (int n = first; n <= end; n += 2) {
                    if (blocked[n] == m || (2 * m - n) % 5 == 0) continue;
                    long u = m * m - n * n, v = 2L * m * n;
                    long base = Math.abs((2 * u - v) * (u + 2 * v)) / 2;
                    total += limit / base;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(count(100000000000000000L));
    }
}
