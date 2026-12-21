class Solver {
    static final long mod = 1000000007;

    static long solve(int n) {
        long[] inv = new long[n+1], pairs = new long[n+1], phi = new long[n+1];
        inv[1] = 1;
        for (int i = 1; i <= n; ++i) phi[i] = i;
        long harmonic = 0, swaps = 0;
        for (int i = 1; i <= n; ++i) {
            if (i > 1) inv[i] = mod - mod/i * inv[(int)(mod%i)] % mod;
            if (i > 1 && phi[i] == i)
                for (int j = i; j <= n; j += i) phi[j] -= phi[j]/i;
            pairs[i] = (pairs[i-1] + 2*harmonic*inv[i]) % mod;
            harmonic = (harmonic + inv[i]) % mod;
            if (i % 2 == 0) swaps += inv[i];
        }
        swaps %= mod;
        long both = (n - harmonic + mod) % mod;
        for (int d = 1; d <= n; ++d) {
            long term = phi[d]*inv[d] % mod * inv[d] % mod;
            both = (both + term*pairs[n/d]) % mod;
        }
        long scale = inv[n]*inv[n-1] % mod * ((mod+1)/2) % mod;
        long a = ((long)n*(n-1) - both + swaps + mod) % mod * scale % mod;
        long b = ((n - n*harmonic + both - swaps) % mod + mod) % mod;
        b = b * scale % mod * inv[n-2] % mod;
        long rank = 1, fact = 1;
        for (int r = 1; r < n; ++r) {
            fact = fact*r % mod;
            rank = (rank + fact*r % mod * ((a + (r-1)*b) % mod)) % mod;
        }
        fact = fact*n % mod;
        return fact*fact % mod * rank % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
