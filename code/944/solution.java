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

        long ans = 0, before = pow2(n-1);
        for (long left = 2; left <= n; ) {
            long q = n/left, right = n/q;
            long after = pow2(n-right);
            long x = q % mod;
            long triangle = x*(x+1)/2 % mod;
            ans = (ans + (before-after)*triangle) % mod;
            before = after;
            left = right+1;
        }
        return (ans+mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
