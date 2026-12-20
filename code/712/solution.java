class Solver {
    static long solve(long n) {
        final long mod = 1000000007;
        int r = (int) Math.sqrt(n);
        long[] small = new long[r + 1], large = new long[r + 1];
        for (int i = 1; i <= r; ++i) {
            small[i] = i - 1;
            large[i] = n / i - 1;
        }
        long total = 0;
        for (int p = 2; p <= r; ++p) {
            long before = small[p - 1];
            if (small[p] == before) continue;
            for (long q = n / p; q > 0; q /= p)
                total += q % mod * ((n - q) % mod) % mod;

            long square = (long) p * p;
            int end = (int) Math.min(r, n / square);
            int split = Math.min(end, r / p);
            for (int i = 1; i <= split; ++i)
                large[i] -= large[i * p] - before;
            for (int i = split + 1; i <= end; ++i)
                large[i] -= small[(int) (n / ((long) i * p))] - before;
            for (int x = r; x >= square; --x)
                small[x] -= small[x / p] - before;
        }
        long previous = small[r];
        for (int i = r; i >= 1; --i) {
            total += (large[i] - previous) % mod * i % mod * ((n - i) % mod) % mod;
            previous = large[i];
        }
        return 2 * total % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
