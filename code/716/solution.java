class Solver {
    static final long MOD = 1000000007;

    static long power(int n) {
        long x = 2, y = 1;
        for (; n > 0; n >>= 1) {
            if ((n & 1) != 0) y = y * x % MOD;
            x = x * x % MOD;
        }
        return y;
    }

    // Counts for one orientation and both, then the respective length sums.
    static long[] stats(int n) {
        long x = power(n);
        return new long[] {x - n - 1, x - 2 * n, (n * x - 2 * (x - 1)) % MOD,
                (n * (x + 2) - 4 * (x - 1)) % MOD};
    }

    static long solve(int h, int w) {
        long[] r = stats(h), c = stats(w);
        long nodes = (long) h * w * power(h + w) % MOD;
        long covered = (2 * r[2] * c[2] - r[3] * c[3]) % MOD;
        long components = (2 * r[0] * c[0] - r[1] * c[1]) % MOD;
        return (nodes - covered + components + 2 * MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000, 20000));
    }
}
