class Solver {
    static final long MOD = 76543217;

    static long power(long x, long e) {
        long result = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) result = result * x % MOD;
            x = x * x % MOD;
        }
        return result;
    }

    static long hooks(int rows, int cols, int shift) {
        long result = 1;
        for (int d = 1; d < rows + cols; ++d) {
            int count = Math.min(Math.min(rows, cols), Math.min(d, rows + cols - d));
            result = result * power(d + shift, count) % MOD;
        }
        return result;
    }

    static long solve(int m, int n) {
        int side = m - n;
        long arm = hooks(side, n, 0);
        long denominator = hooks(side, side, 2 * n) * arm % MOD * arm % MOD;
        int cells = m * m - n * n;
        long numerator = 1;
        if (cells < MOD / 2) {
            for (int i = 2; i <= cells; ++i) numerator = numerator * i % MOD;
        } else {
            numerator = MOD - 1;
            for (int i = cells + 1; i < MOD; ++i) denominator = denominator * i % MOD;
        }
        return numerator * power(denominator, MOD - 2) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000, 5000));
    }
}
