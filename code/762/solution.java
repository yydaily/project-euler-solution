class Solver {
    static final long MOD = 1000000000;

    // Extract powers of the requested parity from f(x)*g(-x).
    static long[] parityProduct(long[] f, long[] g, int bit) {
        long[] out = new long[f.length];
        for (int i = 0; i < f.length; ++i) {
            for (int j = bit ^ (i & 1); j < g.length; j += 2) {
                long term = f[i]*g[j];
                out[(i+j)/2] += (j & 1) == 1 ? -term : term;
            }
        }
        for (int i = 0; i < out.length; ++i) out[i] %= MOD;
        return out;
    }

    static int solve(int n) {
        // Generating function for the states reachable from (1, 0, 0, 0).
        long[] p = {1, 0, -2, -2, -1, 3, 0, 2};
        long[] q = {1, -2, -2, 1, 3, 5, -4, 2, -4};
        for (--n; n > 0; n /= 2) {
            p = parityProduct(p, q, n & 1);
            q = parityProduct(q, q, 0);
        }
        return (int)((p[0] + MOD) % MOD);
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
