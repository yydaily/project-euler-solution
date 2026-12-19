class Solver {

    static final long MOD = 1000004321;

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

    static long solve(long n) {
        long[][] m = new long[10][10];
        for (int i = 0; i < 9; ++i) m[9][i] = 6;
        m[9][9] = 3;
        m[0][9] = 2;
        for (int i = 1; i < 9; ++i) {
            int a = i / 3, b = i % 3;
            if (a > 0 && b > 0) m[i][i-4] = 1;
            else for (int c = 0; c < 3; ++c)
                m[i][a > 0 ? 3*(a-1)+c : 3*c+b-1] = 2;
        }
        long[][] p = power(m, n-1);
        long ans = 0;
        for (int i = 0; i < 10; ++i)
            ans += (i == 9 ? 4 : 12) * (p[i][0] + p[i][9]);
        return ans % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
