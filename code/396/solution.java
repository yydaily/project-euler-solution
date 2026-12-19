class Solver {
    static final long MOD = 1000000000;

    static long advance(long t, boolean large) {
        // For exponents >= 9, adding MOD preserves both prime-power residues.
        long exponent = large ? t + MOD : t;
        long factor = 2;
        while (exponent > 0) {
            if ((exponent & 1) != 0) t = t * factor % MOD;
            factor = factor * factor % MOD;
            exponent >>= 1;
        }
        return t;
    }

    static long length(int n) {
        long t = 3 + (n & 1);
        if ((n & 2) != 0) t *= 2;
        if ((n & 4) != 0) t = advance(t, false);
        if ((n & 8) != 0) {
            long rounds = t;
            for (int i = 0; i < rounds; ++i) {
                long next = advance(t, i > 0);
                if (i > 0 && next == t) break;
                t = next;
            }
        }
        return (t + MOD - 3) % MOD;
    }

    public static void main(String[] args) {
        long total = 0;
        for (int n = 1; n < 16; ++n) total += length(n);
        System.out.println(total % MOD);
    }
}
