class Solver {
    static final long MOD = 1000000007;

    static long[] factor(int d) {
        long[] p = new long[d+1];
        p[0] = 1;
        p[d] = MOD-1;
        return p;
    }

    static long[] multiply(long[] a, long[] b) {
        int m = a.length, n = b.length;
        long[] c = new long[m+n-1];
        for (int i = 0; i < m; ++i)
            for (int j = 0; j < n; ++j)
                c[i+j] = (c[i+j]+a[i]*b[j]) % MOD;
        return c;
    }

    static long[] parity(long[] a, int bit) {
        int n = a.length;
        long[] b = new long[(n+1-bit)/2];
        for (int i = bit; i < n; i += 2) b[i/2] = a[i];
        return b;
    }

    static long coefficient(long[] p, long[] q, int n) {
        while (n > 0) {
            long[] neg = q.clone();
            for (int i = 1; i < q.length; i += 2) neg[i] = MOD-q[i];
            p = parity(multiply(p, neg), n%2);
            q = parity(multiply(q, neg), 0);
            n /= 2;
        }
        return p[0];
    }

    static long solve(int n) {
        int[][] terms = {{0,0,2,1}, {1,1,3,-1}, {3,5,1,1}};
        long[] base = multiply(factor(1), multiply(factor(2), factor(3)));
        base = multiply(base, base);
        long ans = 0;
        for (int[] a : terms)
            for (int[] b : terms) {
                int index = n-a[1]-b[1];
                if (index < 0) continue;
                long[] p = multiply(factor(a[2]), factor(b[2]));
                long[] q = multiply(base, factor(4+a[0]+b[0]));
                ans += a[3]*b[3]*coefficient(p, q, index);
            }
        return (ans % MOD + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
