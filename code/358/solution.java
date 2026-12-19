class Solver {
    static long power10(long e, long mod) {
        long base = 10, result = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) result = result * base % mod;
            base = base * base % mod;
        }
        return result;
    }

    static boolean fullPeriod(long p) {
        for (long d = 2; d * d <= p; ++d) {
            if (p % d == 0) return false;
        }
        long t = p - 1;
        for (long q = 2; q * q <= t; ++q) {
            if (t % q != 0) continue;
            if (power10((p - 1) / q, p) == 1) return false;
            while (t % q == 0) t /= q;
        }
        return t == 1 || power10((p - 1) / t, p) != 1;
    }

    static long solve() {
        final long low = 100000000000L / 138 + 1, high = 100000000000L / 137;
        // 56789 * 9891 = -1 (mod 100000).
        long first = low + (100000 + 9891 - low % 100000) % 100000;
        for (long p = first; p <= high; p += 100000) {
            if (fullPeriod(p)) return 9 * (p - 1) / 2;
        }
        throw new IllegalStateException("Missing cyclic number");
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
