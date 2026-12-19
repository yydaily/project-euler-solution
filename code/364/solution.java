class Solver {
    static final long MOD = 100000007;

    static long power(long x, long e) {
        long r = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) r = r * x % MOD;
            x = x * x % MOD;
        }
        return r;
    }

    static long solve(int n) {
        int m = (n + 1) / 2;
        long[] fact = new long[m+1], inv = new long[m+1];
        fact[0] = 1;
        for (int i = 1; i <= m; ++i) fact[i] = fact[i-1] * i % MOD;
        inv[m] = power(fact[m], MOD - 2);
        for (int i = m; i > 0; --i) inv[i-1] = inv[i] * i % MOD;

        long total = 0;
        for (int edges = 0; edges <= 2; ++edges) {
            // d double gaps, a occupied seats after phase one: n = 2a - 1 + d + edges.
            int start = (n + 4 - edges) / 3;
            long choices = power(2, n + 1 - edges - 2 * start);
            for (int a = start; 2 * a <= n + 1 - edges; ++a) {
                int d = n + 1 - edges - 2 * a;
                long layouts = fact[a-1] * inv[d] % MOD * inv[a-1-d] % MOD;
                long orders = fact[a] * fact[d+edges] % MOD * fact[a-1] % MOD;
                total += (edges == 1 ? 2 : 1) * layouts * orders % MOD * choices % MOD;
                choices = choices * ((MOD + 1) / 4) % MOD;  // d decreases by two.
            }
        }
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
