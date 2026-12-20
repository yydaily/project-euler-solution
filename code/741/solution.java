class Solver {
    static final long MOD = 1000000007;

    static long solve(int n) {
        long f0 = 0, f1 = 1, d0 = 0, d1 = 0, d2 = 0, d3 = 1;
        for (long i = 1; i <= n; ++i) {
            long j = i - 1;
            long f = (j * f1 + j * j % MOD * f0 % MOD * 500000004) % MOD * i % MOD;
            long term = (j - 1) * (j - 2) / 2 % MOD * d0 % MOD;
            long d = j * ((2 * d3 - (j - 2) * d2 % MOD - term + 2 * MOD) % MOD) % MOD;
            f0 = f1;
            f1 = f;
            d0 = d1;
            d1 = d2;
            d2 = d3;
            d3 = d;
        }
        long odd = n % 2, m = n / 2;
        long h0 = 0, h1 = 1, q0 = 0, q1 = 0, q2 = 1, mirror = 1;
        for (long i = 1; i <= m; ++i) {
            long j = i - 1;
            long h = ((4 * j + 1 + 4 * odd) * h1 + 4 * j * j % MOD * h0) % MOD * i % MOD;
            long q = ((2 * j + 1) * q2 - j * q1 + 2 * j * (j - 1) % MOD * q0) % MOD;
            h0 = h1;
            h1 = h;
            q0 = q1;
            q1 = q2;
            q2 = (q + MOD) % MOD;
            mirror = mirror * ((2 * i - 1) * i % MOD) % MOD;
        }
        long extra = odd != 0 ? 2 * m * m % MOD * h0 : h1 + 2 * q2 + 2 * mirror;
        return (f1 + 2 * d3 + extra) % MOD * 125000001 % MOD;
    }

    public static void main(String[] args) {
        System.out.println((solve(823543) + solve(16777216)) % MOD);
    }
}
