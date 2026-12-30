class Solver {
    static final long MOD = 100000000;

    static long solve(long n) {
        // Handle k <= root directly and count the remaining quotients by layers.
        long root = (long) Math.sqrt(n);
        long total = 0, q = n;
        for (long k = 1; k <= root; ++k) {
            long following = n / (k + 1);
            total += (q % MOD) * ((following + 1) % MOD) + 2 * k * (q - root);
            total %= MOD;
            q = following;
        }
        total = (total - q * (q + 1) / 2 % MOD + MOD) % MOD;

        // Count ordered triples with product <= n by inclusion-exclusion.
        long c = 1;
        while ((c + 1) * (c + 1) * (c + 1) <= n) ++c;
        long triples = c * c * c;
        for (long i = 1; i <= c; ++i) {
            long x = n / i, r = (long) Math.sqrt((double) x);
            // Symmetry pairs (i,j) and (j,i) in the c by c square.
            long pairs = x / i;
            for (long j = i + 1; j <= r; ++j) pairs += 2 * (x / j);
            triples += 3 * (pairs - r * r);
        }
        return (total - triples % MOD + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
