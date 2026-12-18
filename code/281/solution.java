class Solver {
    static final long LIMIT = 1000000000000000L;

    static int gcd(int x, int y) {
        while (y != 0) {
            int r = x % y;
            x = y;
            y = r;
        }
        return x;
    }

    static long arrangements(int m, int n) {
        long ways = 1, bound = LIMIT * m * n;
        for (int k = 2; k <= m; ++k) {
            long choose = 1;
            for (int i = 1; i <= n; ++i)
                choose = choose * ((k - 1) * n + i) / i;
            if (ways > bound / choose)
                return bound + 1;
            ways *= choose;
        }
        return ways;
    }

    static long solve() {
        long total = 0;
        for (int m = 2; arrangements(m, 1) <= m * LIMIT; ++m) {
            for (int n = 1; arrangements(m, n) <= LIMIT * m * n; ++n) {
                // Only rotations by a multiple of m can fix a coloring.
                long fixed = 0;
                for (int j = 0; j < n; ++j)
                    fixed += arrangements(m, gcd(n, j));
                long count = fixed / (m * n);
                if (count <= LIMIT)
                    total += count;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
