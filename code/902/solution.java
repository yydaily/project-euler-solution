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
        long total = fact[m];
        for (int a = 1; a <= m; ++a) {
            int u = a*(a-1)/2;
            for (int b = 1; b <= m; ++b) {
                int v = b*(b-1)/2, g = gcd(a,b);
                int[] wins = new int[g];
                for (int i = 0; i < a; ++i)
                    for (int j = 0; j < b; ++j)
                        if (pos[u+i] > pos[v+j]) ++wins[(i+b-j)%g];

                long subtotal = 0;
                for (int i = 0; i < a; ++i) {
                    int count = 0;
                    for (int j = 0; j < b; ++j)
                        if (pos[u+i] < pos[v+j]) count += wins[(i+b-j)%g];
                    subtotal += fact[n-1-pos[u+i]]*count;
                }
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
