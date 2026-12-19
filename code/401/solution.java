class Solver {
    static final long MOD = 1000000000;

    static long squares(long n) {
        long a = n, b = n + 1, c = 2 * n + 1;
        if (a % 2 == 0) a /= 2;
        else b /= 2;
        if (a % 3 == 0) a /= 3;
        else if (b % 3 == 0) b /= 3;
        else c /= 3;
        return (a % MOD) * (b % MOD) % MOD * (c % MOD) % MOD;
    }

    static long solve(long n) {
        long m = (long)Math.sqrt(n);
        long overlap = squares(m), sum = 0;
        for (long i = 1; i <= m; ++i) {
            long q = n / i;
            sum += (i * i % MOD) * (q % MOD) % MOD + squares(q) - overlap;
        }
        return (sum % MOD + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L));
    }
}
