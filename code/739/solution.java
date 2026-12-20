class Solver {
    static long solve(int n) {
        if (n == 1) return 1;
        final long mod = 1000000007;
        long prev = 1, cur = 3, cat = 1, fact = 1;
        for (long i = 2; i < n; ++i) {
            long nextCat = (4 * i - 6) * cat % mod;
            long value = (4 * cur + (i - 1) * prev - 2 * cat + 2 * mod) % mod;
            prev = cur;
            cur = (i * value - 4 * nextCat + 4 * mod) % mod;
            cat = nextCat;
            fact = fact * i % mod;
        }
        // Unscale by (n-1)! with a single modular inverse.
        for (long e = mod - 2; e > 0; e >>= 1) {
            if ((e & 1) != 0) cur = cur * fact % mod;
            fact = fact * fact % mod;
        }
        return cur;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
