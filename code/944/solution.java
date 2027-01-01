class Solver {
    static final long mod = 1234567891;
    static final long[][] table = new long[3][65536];

    static long pow2(long e) {
        long v = table[0][(int)e & 65535] * table[1][(int)(e >> 16) & 65535] % mod;
        return v * table[2][(int)(e >> 32)] % mod;
    }

    static long solve(long n) {
        long step = 2;
        for (int i = 0; i < 3; ++i) {
            long v = 1;
            for (int j = 0; j < 65536; ++j) {
                table[i][j] = v;
                v = v*step % mod;
            }
            step = v;
        }

        long root = (long)Math.sqrt(n);
        while ((root+1)*(root+1) <= n) ++root;
        while (root*root > n) --root;

        // Consecutive exponents for the small indices.
        long first = pow2(n-root), bit = first, ans = 0;
        for (long i = root; i >= 2; --i) {
            long x = n/i % mod, triangle = x*(x+1)/2 % mod;
            ans = (ans + bit*triangle) % mod;
            bit = (bit+bit) % mod;
        }

        // Combine the two contributions at each shared block boundary.
        long top = n/(root+1);
        ans = (ans + first*(top*(top+1)/2 % mod)) % mod;
        for (long q = 1; q <= top; ++q)
            ans = (ans - q*pow2(n-n/q)) % mod;
        return (ans+mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
