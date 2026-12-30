class Solver {
    static final long MOD = 982451653;

    static long solve(long n) {
        // k is the first block not completely covered, possibly starting at n+1.
        long k = ((long) Math.sqrt(8 * n + 17) - 3) / 2;
        long start = k * (k + 3) / 2;
        long cut = k + 2 - (n - start);
        long fact = 1, omitted = 0, partial = 0, twice = 2;
        for (long j = 2; j <= k + 2; ++j) {
            // Both sums use (j-1)! when the newly added factor is omitted.
            omitted = (j * omitted + fact) % MOD;
            if (j >= cut) partial = (j * partial + fact) % MOD;
            long updated = fact * j % MOD;
            if (j < k + 2) {
                // Twice the exceptional product is (j-1)! + j!.
                twice = (twice + (j - 2) * (2 * omitted + fact + updated)) % MOD;
            }
            fact = updated;
        }
        return (twice * ((MOD + 1) / 2) + k * partial) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
