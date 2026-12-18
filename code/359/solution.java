class Solver {
    static final long MOD = 100000000;

    static long guest(long f, long r) {
        long a = f / 2;
        long first = f == 1 ? 1 : 2 * (a % MOD) * ((f - a) % MOD) % MOD;
        long root = f == 1 ? 2 : (2 * a + 1) % MOD;
        long pairs = ((r - 1) / 2) % MOD;
        long odd = (first + pairs * (2 * root + 2 * pairs - 1)) % MOD;
        if (r % 2 == 1) return odd;
        long next = (root + 2 * pairs) % MOD;
        return (next * next + MOD - odd) % MOD;
    }

    static long solve() {
        final long target = 71328803586048L;
        long total = 0;
        for (long two = 1; two <= (1L << 27); two *= 2) {
            long f = two;
            for (int b = 0; b <= 12; ++b) {
                total += guest(f, target / f);
                f *= 3;
            }
        }
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
