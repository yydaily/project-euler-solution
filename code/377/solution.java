class Solver {
    static final long MOD = 1000000000;

    static long[][] multiply(long[][] a, long[][] b) {
        long[][] c = new long[18][18];
        for (int i = 0; i < 18; ++i)
            for (int k = 0; k < 18; ++k)
                for (int j = 0; j < 18; ++j)
                    c[i][j] = (c[i][j] + a[i][k]*b[k][j]) % MOD;
        return c;
    }

    public static void main(String[] args) {
        // Nine counts followed by nine sums, most recent first.
        long[][] m = new long[18][18];
        for (int i = 0; i < 9; ++i) {
            m[0][i] = 1;
            m[9][i] = i + 1;
            m[9][i+9] = 10;
        }
        for (int i = 1; i < 9; ++i) m[i][i-1] = m[i+9][i+8] = 1;
        long total = 0;
        for (int i = 1; i <= 17; ++i) {
            long[][] square = multiply(m, m);
            long[][] fourth = multiply(square, square);
            long[][] eighth = multiply(fourth, fourth);
            m = multiply(multiply(eighth, fourth), m);
            // The initial vector has only count(0) = 1.
            total += m[9][0];
        }
        System.out.printf("%09d%n", total % MOD);
    }
}
