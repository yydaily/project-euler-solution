class Solver {
    static final long MOD = 1000000007;

    static long power(long a, long e) {
        long result = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) result = result * a % MOD;
            a = a * a % MOD;
        }
        return result;
    }

    static long solve(long k, long n) {
        long ratio = power(500000004, 2 * (n / k));
        long term = power(2, n), total = term, fact = 1;
        for (long i = 1; i <= k / 2; ++i) {
            long j = k - 2 * i + 1;
            term = term * (j * (j + 1) % MOD) % MOD * ratio % MOD;
            total = (total * (i * i % MOD) + term) % MOD;
            fact = fact * i % MOD;
        }
        return total * power(fact * fact % MOD, MOD - 2) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000, 10000000000000000L));
    }
}
