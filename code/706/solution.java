class Solver {

    static final long MOD = 1000000007;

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

    static long solve(int digits) {
        long[][] m = new long[27][27];
        for (int i = 0; i < 27; ++i) {
            int a = i/9, b = i/3%3, c = i%3;
            m[i][9*((a+1)%3)+3*b+c] += 4;
            m[i][9*((c+1)%3)+3*a+b] += 3;
            m[i][9*((b+1)%3)+3*c+a] += 3;
        }
        long[][] paths = power(m, digits-1);
        long total = 0;
        for (int i = 0; i < 27; ++i) {
            int a = i/9, b = i/3%3, c = i%3;
            int twos = (a == 2 ? 1 : 0)+(b == 2 ? 1 : 0)+(c == 2 ? 1 : 0);
            // The first digit has three choices in each residue class.
            if (twos%3 == 0)
                total += 3*(paths[18][i]+paths[12][i]+paths[10][i]);
        }
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
