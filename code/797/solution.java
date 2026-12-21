class Solver {
    static final long MOD = 1000000007;

    static long solve(int n) {
        long[] f = new long[n+1], inv = new long[n+1];
        boolean[] composite = new boolean[n+1];
        long power = 1, product = 1;
        for (int i = 1; i <= n; ++i) {
            power = power*2 % MOD;
            f[i] = power-1;
            inv[i] = product;
            product = product*f[i] % MOD;
        }
        // Invert the entire list with one exponentiation.
        if (product == 0) throw new ArithmeticException("Non-invertible value");
        long back = 1;
        for (long e = MOD-2; e > 0; e /= 2) {
            if (e%2 == 1) back = back*product % MOD;
            product = product*product % MOD;
        }
        for (int i = n; i >= 1; --i) {
            inv[i] = inv[i]*back % MOD;
            back = back*f[i] % MOD;
        }
        // Multiplicative inversion yields Phi_i(2).
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            for (int i = n/p; i >= 1; --i) {
                int j = i*p;
                if (i > 1) composite[j] = true;
                f[j] = f[j]*inv[i] % MOD;
                inv[j] = inv[j]*f[i] % MOD;
            }
        }
        for (int i = 1; i <= n; ++i) ++f[i];
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            for (int i = 1; i <= n/p; ++i) f[i*p] = f[i*p]*f[i] % MOD;
        }
        // Additive inversion isolates the least exponent.
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            for (int i = n/p; i >= 1; --i) f[i*p] = (f[i*p]+MOD-f[i]) % MOD;
        }
        long total = 0;
        for (int i = 1; i <= n; ++i) total += f[i];
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
