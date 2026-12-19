class Solver {
    static long mod = 1000000000;

    static long[][] multiply(long[][] a, long[][] b) {
        long[][] c = new long[a.length][6];
        for (int i = 0; i < a.length; i++)
            for (int j = 0; j < 6; j++)
                for (int k = 0; k < 6; k++)
                    c[i][j] = (c[i][j] + a[i][k] * b[k][j]) % mod;
        return c;
    }

    static long solve(long n) {
        if (n == 0) return 1;
        long[][] state = {{7, 0, 0, 0, 0, 0}};
        long[][] step = new long[6][6];
        for (int i = 0; i < 6; i++) {
            // The longest distinct suffix currently has length i+1.
            for (int j = 0; j <= i; j++) step[i][j] = 1;
            if (i < 5) step[i][i + 1] = 6 - i;
        }
        for (n--; n > 0; n >>= 1) {
            if ((n & 1) != 0) state = multiply(state, step);
            step = multiply(step, step);
        }
        long total = 0;
        for (long count : state[0]) total += count;
        return total % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
