class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long countTriples(int limit) {
        int bound = limit - 1;
        long total = 0;
        for (int m = 1; m * m <= bound; m += 2) {
            int last = (int) Math.sqrt((bound + m * m) / 2) - m;
            for (int n = 1; n <= last; ++n) {
                if (gcd(m, n) != 1)
                    continue;
                int base = m * m + 2 * n * n;
                int cost = base + 4 * m * n;
                // Two orders for unequal sides, one for the symmetric case.
                total += 2 * (bound / cost) + bound / (cost + base);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(countTriples(100000000));
    }
}
