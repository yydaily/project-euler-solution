class Solver {
    static final long MOD = 100000000;

    static long solve(long n) {
        // Adjacent quotient products and the ordinary divisor summatory function.
        long total = 0;
        for (long k = 1, end; k <= n; k = end + 1) {
            long q = n / k;
            end = n / q;
            long count = (end - k) * q + n / (end + 1) + end - k + 1;
            total = (total + (q % MOD) * (count % MOD)) % MOD;
        }

        // Count ordered triples with product <= n by inclusion-exclusion.
        long c = 1;
        while ((c + 1) * (c + 1) * (c + 1) <= n) ++c;
        long triples = c * c * c;
        for (long i = 1; i <= c; ++i) {
            long x = n / i, r = (long) Math.sqrt((double) x);
            long pairs = 0;
            for (long j = 1; j <= c; ++j) pairs += x / j;
            for (long j = c + 1; j <= r; ++j) pairs += 2 * (x / j);
            triples += 3 * (pairs - r * r);
        }
        return (total - triples % MOD + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
