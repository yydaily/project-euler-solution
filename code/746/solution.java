class Solver {
    static long solve(int limit) {
        final long mod = 1000000007;
        int size = 4 * limit;
        long[] fact = new long[size+1], inv = new long[size+1];
        long[] a = new long[limit+1], b = new long[limit+1];
        fact[0] = 1;
        for (int i = 1; i <= size; ++i) fact[i] = fact[i-1] * i % mod;
        long base = fact[size];
        inv[size] = 1;
        for (long e = mod - 2; e > 0; e >>= 1) {
            if ((e & 1) != 0) inv[size] = inv[size] * base % mod;
            base = base * base % mod;
        }
        for (int i = size; i > 0; --i) inv[i-1] = inv[i] * i % mod;

        long power = 1;
        for (int j = 0; j <= limit; ++j) {
            a[j] = power * inv[j] % mod;
            b[j] = fact[2*j] * fact[2*j] % mod * inv[4*j] % mod * inv[j] % mod;
            power = power * (mod - 4) % mod;
        }
        long total = 0;
        for (int n = 2; n <= limit; ++n) {
            long row = 0;
            for (int j = 0; j <= n; ++j)
                row += a[n-j] * b[j] % mod * fact[n+3*j-1] % mod;
            total = (total + 8 * n * fact[n] % mod * (row % mod)) % mod;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2021));
    }
}
