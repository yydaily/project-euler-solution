class Solver {
    static final long MOD = 100_000_000;

    static long[][] multiply(long[][] a, long[][] b) {
        long[][] result = new long[5][5];
        for (int i = 0; i < 5; ++i) {
            for (int j = 0; j < 5; ++j) {
                for (int k = 0; k < 5; ++k) result[i][j] += a[i][k] * b[k][j];
                result[i][j] %= MOD;
            }
        }
        return result;
    }

    static long tours(long n) {
        // Rows are destination states: 14, (12 or 34), 23, 12|34, 14|23.
        long[][] step = {
            {0, 1, 1, 1, 0},
            {2, 0, 0, 0, 2},
            {1, 0, 0, 0, 0},
            {0, 1, 0, 1, 0},
            {1, 0, 0, 0, 1},
        };
        long[][] power = new long[5][5];
        for (int i = 0; i < 5; ++i) power[i][i] = 1;
        for (--n; n > 0; n >>= 1) {
            if ((n & 1) != 0) power = multiply(power, step);
            step = multiply(step, step);
        }
        // Start at 14. Only 14 and 14|23 can close a single cycle.
        return (power[0][0] + power[4][0]) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(tours(1_000_000_000_000L));
    }
}
