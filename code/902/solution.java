class Solver {
    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b, a % b);
    }

    static final long mod = 1000000007;

    static long solve(int m) {
        int n = m*(m+1)/2;
        int[] pos = new int[n];
        long[] fact = new long[n+1], inv = new long[n+1];
        fact[0] = inv[1] = 1;
        for (int i = 1; i <= n; ++i) {
            pos[(int)(mod*i % n)] = i-1;
            fact[i] = fact[i-1]*i % mod;
            if (i > 1) inv[i] = mod - mod/i * inv[(int)(mod%i)] % mod;
        }
        Integer[][] order = new Integer[m+1][];
        for (int a = 1; a <= m; ++a) {
            int u = a*(a-1)/2;
            order[a] = new Integer[a];
            for (int i = 0; i < a; ++i) order[a][i] = i;
            java.util.Arrays.sort(order[a], (i, j) -> Integer.compare(pos[u+i], pos[u+j]));
        }
        long total = fact[m];
        for (int a = 1; a <= m; ++a) {
            int u = a*(a-1)/2;
            for (int b = 1; b <= m; ++b) {
                int v = b*(b-1)/2, g = gcd(a,b);
                int[] seen = new int[g], wins = new int[g];
                long[] weights = new long[g];
                int j = 0;
                for (int i : order[a]) {
                    int x = pos[u+i];
                    // Count strictly smaller labels in each right index class.
                    while (j < b && pos[v+order[b][j]] < x) {
                        ++seen[order[b][j]%g];
                        ++j;
                    }
                    for (int r = 0; r < g; ++r) {
                        int d = (i+g-r)%g;
                        if (a == b && d == 0) continue;
                        wins[d] += seen[r];
                        weights[d] += (b/g-seen[r])*fact[n-1-x];
                    }
                }
                long subtotal = 0;
                for (int d = 0; d < g; ++d) subtotal += wins[d]*weights[d];
                long times = fact[m]*g % mod * inv[a] % mod * inv[b] % mod;
                total = (total + subtotal % mod * times) % mod;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
