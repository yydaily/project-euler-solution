class Solver {
    static final long MOD = 1475789056;  // 14^8

    static long phi(long n) {
        long result = n;
        for (int p : new int[]{2, 3, 7})
            if (n % p == 0)
                result -= result / p;
        return result;
    }

    static long tower(int height, long mod) {
        if (mod == 1)
            return 0;
        if (height <= 3) {
            final int[] small = {1, 2, 4, 16};
            return small[height] % mod;
        }
        // Lift the exponent so that the power vanishes modulo the 2-part.
        long period = phi(mod);
        long exponent = tower(height - 1, period) + period;
        long base = 2, value = 1;
        while (exponent > 0) {
            if (exponent % 2 == 1)
                value = value * base % mod;
            base = base * base % mod;
            exponent /= 2;
        }
        return value;
    }

    static long solve() {
        int height = 3;
        for (long m = MOD; m > 1; m = phi(m))
            ++height;
        long stable = tower(height, MOD);
        return (1 + 3 + 7 + 61 + tower(7, MOD) + 2 * stable - 9) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
