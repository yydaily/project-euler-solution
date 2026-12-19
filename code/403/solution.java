class Solver {
    static final long MOD = 600000000;

    static long triangle(long n) {
        n %= 2 * MOD;
        return n * (n + 1) / 2 % MOD;
    }

    static long sixPoints(long d) {
        d %= MOD;
        return (d * d % MOD * d + 5 * d + 6) % MOD;
    }

    static long solve(long n) {
        long t = triangle(n);
        long total = (6 + 2 * (t * t + 5 * t + 6 * n) - 2 * sixPoints(n - 1)) % MOD;
        for (long i = 1; i * i <= n; ++i) {
            long end = n / i;
            long a = triangle(end), b = triangle(i - 1);
            long sum = (a - b + MOD) % MOD;
            long factor = (4 * (a + b) + 12 * i * i + 20) % MOD;
            total = (total + sum * factor + 24 * (end - i + 1) - sixPoints(2 * i)) % MOD;
        }
        return (total + MOD) % MOD / 6;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
