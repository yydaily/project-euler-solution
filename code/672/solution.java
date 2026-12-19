class Solver {

    static final long MOD = 1117117717;

    static long[][] multiply(long[][] a, long[][] b) {
        int d = a.length;
        long[][] c = new long[d][d];
        for (int i = 0; i < d; ++i)
            for (int k = 0; k < d; ++k)
                for (int j = 0; j < d; ++j)
                    c[i][j] = (c[i][j] + a[i][k] * b[k][j]) % MOD;
        return c;
    }

    static long[][] power(long[][] a, long n) {
        int d = a.length;
        long[][] res = new long[d][d];
        for (int i = 0; i < d; ++i) res[i][i] = 1;
        for (; n > 0; n /= 2) {
            if (n % 2 == 1) res = multiply(res, a);
            a = multiply(a, a);
        }
        return res;
    }

    static long solve(int k) {
        // Only column zero of state is used: S(m), m, g(m+1), 1.
        long[][] state = new long[4][4], block = new long[4][4];
        state[0][0] = 12;
        state[1][0] = 4;
        state[2][0] = 2;
        state[3][0] = 1;
        for (int i = 0; i < 4; ++i) block[i][i] = 1;
        for (int i = 0; i < 10; ++i) {
            int d = "0431162355".charAt(i) - '0';
            long[][] step = {
                {7, 21, d, (MOD + d*(13-d)/2 - 6) % MOD},
                {0, 7, 0, d}, {0, 0, 1, 6-d}, {0, 0, 0, 1}
            };
            block = multiply(step, block);
            if (i >= 2) state = multiply(step, state);
        }
        return multiply(power(block, k/10-1), state)[0][0];
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000));
    }
}
