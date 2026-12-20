class Solver {
    static long solve(int limit) {
        final long mod = 999999937;
        long total = 0, c = 1, bit = 1;
        for (long a = 1; a <= limit; ++a) {
            if (c * c < a) ++c;
            long exponent = a * a;
            while (2 * bit <= exponent) bit *= 2;
            long x = c, y = 1;
            for (long mask = bit / 2; mask > 0; mask >>= 1) {
                long next = (x * x + (a * y % mod) * y) % mod;
                y = 2 * x * y % mod;
                x = next;
                if ((exponent & mask) != 0) {
                    next = (c * x + a * y) % mod;
                    y = (x + c * y) % mod;
                    x = next;
                }
            }
            total += 2 * x - (c * c == a ? 0 : 1);
        }
        return total % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(5000000));
    }
}
