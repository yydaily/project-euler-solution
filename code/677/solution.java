class Solver {
    static final long MOD = 1000000007;

    static long conv(long[] a, long[] b, int n, int step) {
        long result = 0;
        for (int i = 1; i <= n/step; ++i)
            result = (result + a[i]*b[n-i*step]) % MOD;
        return result;
    }

    static long pairCount(long[] f, int n) {
        long result = 0;
        for (int i = 1; 2*i < n; ++i)
            result = (result + f[i]*f[n-i]) % MOD;
        if (n%2 == 0) {
            long half = f[n/2];
            result = (result + half*(half+1)/2) % MOD;
        }
        return result;
    }

    static long tripleCount(long[] f, long[] pairs, int n) {
        long three = conv(f, pairs, n, 1) + conv(f, f, n, 2);
        if (n%3 == 0) three += f[n/3];
        return three * 333333336 % MOD;
    }

    static long extend(long[] f, long[] pairs, int n) {
        pairs[n] = pairCount(f, n);
        return tripleCount(f, pairs, n);
    }

    static long solve(int n) {
        long[] a = new long[n+1], c = new long[n+1], y = new long[n+1];
        long[] a2 = new long[n+1], c2 = new long[n+1], a3 = new long[n+1];
        for (int m = 0; m < n; ++m) {
            int empty = m == 0 ? 1 : 0;
            a3[m] = extend(a, a2, m);
            c2[m] = pairCount(c, m);
            c[m+1] = (2*(empty+a[m]+a2[m])+a3[m]) % MOD;
            y[m+1] = (empty+c[m]+c2[m]) % MOD;
            a[m+1] = (c[m+1]+y[m+1]) % MOD;
        }
        int m = n-1;
        long c3 = tripleCount(c, c2, m);
        long a4 = conv(a, a3, m, 1) + conv(a, a2, m, 2) + conv(a, a, m, 3);
        if (m%4 == 0) a4 += a[m/4];
        long vertices = a[n]+a4*250000002 % MOD+a3[m]+c3;
        long directed = conv(a, a, n, 1) - conv(y, y, n, 1);
        long fixed = n%2 == 0 ? c[n/2] : 0;
        return ((vertices-(directed-fixed)*500000004) % MOD + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
