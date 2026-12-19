class Solver {
    static final long MOD = 982451653;

    static long solve(long n) {
        // Block k starts at 2 + ... + (k+1). fact = (k+1)!.
        long total = 1, k = 1, start = 2, fact = 2, omitted = 1;
        while (start + k + 1 <= n) {
            omitted = ((k+2)*omitted + fact) % MOD;
            long special = fact * ((MOD+1)/2) % MOD * (k+3) % MOD;
            total = (total + k*(omitted + special)) % MOD;
            fact = fact * (k+2) % MOD;
            start += k + 2;
            ++k;
        }
        if (start <= n) {
            // Sum products omitting one j in [cut, k+2] without any division.
            long cut = k + 2 - (n - start);
            long product = 1, partial = 0;
            for (long j = 2; j <= k+2; ++j) {
                partial = (partial*j + (j >= cut ? product : 0)) % MOD;
                product = product*j % MOD;
            }
            total = (total + k*partial) % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
