class Solver {
    static long power(long a, long e, long mod) {
        long r = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) r = r * a % mod;
            a = a * a % mod;
        }
        return r;
    }

    // Return (F_k, F_{k+1}) modulo m.
    static long[] fib(long k, long m) {
        if (k == 0) return new long[]{0, 1};
        long[] pair = fib(k / 2, m);
        long a = pair[0], b = pair[1];
        long c = a * (2 * b - a + m) % m;
        long d = (a * a + b * b) % m;
        if (k % 2 == 0) return new long[]{c, d};
        return new long[]{d, (c + d) % m};
    }

    public static void main(String[] args) {
        long mod = 1000000007, n = 1;
        for (int i = 0; i < 14; i++) n *= 11;
        long[] f = fib(n - 2, mod - 1);
        long a = power(3, f[1], mod);
        long b = power(2, 2 * f[0] + f[1], mod);
        long aa = a * a % mod, bb = b * b % mod, ab = a * b % mod;
        long x = (4 * aa + 3 * bb + ab) % mod * power(12, mod - 2, mod) % mod;
        long y = 4 * bb - 3 * aa + ab;
        System.out.println((x + y + 3 * mod) % mod);
    }
}
