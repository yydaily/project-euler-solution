class Solver {
    static final long MOD = 100000000;

    // Reduce each product using x^3 = a*x^2 - n.
    static long[] multiply(long[] u, long[] v, long a, int n) {
        long[] w = new long[5];
        for (int i = 0; i < 3; ++i) {
            for (int j = 0; j < 3; ++j) w[i + j] += u[i] * v[j];
        }
        for (int i = 4; i >= 3; --i) {
            long t = w[i] % MOD;
            w[i - 1] += a * t;
            w[i - 3] -= n * t;
        }
        for (int i = 0; i < 3; ++i) w[i] = (w[i] % MOD + MOD) % MOD;
        return new long[]{w[0], w[1], w[2]};
    }

    static long trace(int n, int exponent) {
        long a = (1L << n) % MOD;
        long[] result = {1, 0, 0}, base = {0, 1, 0};
        for (; exponent > 0; exponent /= 2) {
            if (exponent % 2 == 1) result = multiply(result, base, a, n);
            base = multiply(base, base, a, n);
        }
        return (3 * result[0] + a * result[1] + (a * a % MOD) * result[2]) % MOD;
    }

    static long solve() {
        long total = 0;
        for (int n = 1; n <= 30; ++n) total += trace(n, 987654321) - 1;
        return (total + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
