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

    static long block(int k, long n, int mode) {
        int w = mode == 1 ? 2 : 1;
        int v = 9*w, d = v + (mode == 2 ? 0 : 1);
        long[][] m = new long[d][d];
        if (mode == 0) {
            m[v][v] = k-1;
            m[0][v] = k-2;
            for (int i = 0; i < v; ++i) m[v][i] = (k-1)*(k-2);
        } else if (mode == 1) {
            m[v][v] = m[0][v] = m[1][v] = MOD-1;
            for (int i = 0; i < v; ++i) m[v][i] = MOD+2-k;
        }
        for (int i = 1; i < 9; ++i) {
            int a = i/3, b = i%3, x = w*i;
            if (a > 0 && b > 0) {
                for (int t = 0; t < w; ++t) m[x+t][x+t-4*w] = 1;
                continue;
            }
            for (int c = 0; c < 3; ++c) {
                int y = w * (a > 0 ? 3*(a-1)+c : 3*c+b-1);
                if (mode == 1) {
                    int change = a > 0 ? 1 : 0, keep = 1-change;
                    m[x+change][y+change] = m[x+change][y+keep] = MOD-1;
                    m[x+keep][y+keep] = k-2;
                } else m[x][y] = mode == 0 ? k-2 : MOD-1;
            }
        }
        long[][] p = power(m, n);
        long trace = 0;
        for (int i = 0; i < d; ++i) trace += p[i][i];
        return trace % MOD;
    }

    static long inverse(long a, long b) {
        long x = 1, y = 0;
        while (b != 0) {
            long q = a / b, r = a % b, next = x - q*y;
            a = b;
            b = r;
            x = y;
            y = next;
        }
        return (x + MOD) % MOD;
    }

    static long solve(int k, long n) {
        long rooted = block(k,n,0) + (k-1)*block(k,n,1)
                    + (k*k-3*k+1)*block(k,n,2);
        // For the given prime circumference each orbit has size n.
        return rooted % MOD * inverse(n % MOD, MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10, 10004003002001L));
    }
}
